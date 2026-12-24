package model

import (
	"path"
	"slices"
	"strconv"
	"strings"
)

// folderKinds は、ファイル名から、そのフォルダーの種類を推測する表。
func folderKinds() map[string]string {
	return map[string]string{
		"package.json": "Node.js", "go.mod": "Go", "requirements.txt": "Python", "pyproject.toml": "Python",
		"composer.json": "PHP", "Gemfile": "Ruby", "Cargo.toml": "Rust", "pom.xml": "Java", "index.html": "静的サイト",
	}
}

// ignoredFolders は、選ぶ対象にしないフォルダーの名前。
func ignoredFolders() []string { return []string{"node_modules", "vendor", ".git", ".github"} }

// Folder は、ビルドの対象に選べるフォルダー。
type Folder struct {
	// Path は、直下からのパス(直下は ".")。
	Path string `json:"path"`
	// Kinds は、見つかった種類(言語、Dockerfile)。
	Kinds []string `json:"kinds"`
}

// Source は、画面で選ぶための、リポジトリの構成。
type Source struct {
	// Folders は、選べるフォルダー(直下が先頭で、親の直後に子)。
	Folders []Folder `json:"folders"`
	// Dockerfiles は、Dockerfile のパス。
	Dockerfiles []string `json:"dockerfiles"`
}

// ignoredPath は、選ぶ対象にしないパスか(workflow に埋め込めない文字を含むもの、依存の置き場、隠しフォルダー)。
func ignoredPath(entryPath string) bool {
	if !safePathPattern.MatchString(entryPath) {
		return true
	}
	return slices.ContainsFunc(strings.Split(entryPath, "/"), func(part string) bool { return slices.Contains(ignoredFolders(), part) })
}

// isDockerfile は、ファイル名が Dockerfile のものか(大文字と小文字は区別しない)。
func isDockerfile(name string) bool {
	lower := strings.ToLower(name)
	return lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile")
}

// comparePaths は、直下を先頭にし、親の直後に子が来る順に比べる。
func comparePaths(left string, right string) int {
	switch {
	case left == right:
		return 0
	case left == ".":
		return -1
	case right == ".":
		return 1
	}
	// "/" を最小の文字として比べる。
	return strings.Compare(strings.ReplaceAll(left, "/", "\x00"), strings.ReplaceAll(right, "/", "\x00"))
}

// AnalyzeSource は、構成の一覧から、フォルダーと Dockerfile を組み立てる。
func AnalyzeSource(entries []TreeEntry) Source {
	kinds := map[string][]string{".": {}}
	dockerfiles := []string{}
	for _, entry := range entries {
		if ignoredPath(entry.Path) {
			continue
		}
		if entry.Type == "tree" {
			if _, exists := kinds[entry.Path]; !exists {
				kinds[entry.Path] = []string{}
			}
			continue
		}
		directory, name := path.Dir(entry.Path), path.Base(entry.Path)
		kind := folderKinds()[name]
		if isDockerfile(name) {
			dockerfiles = append(dockerfiles, entry.Path)
			kind = "Dockerfile"
		}
		if kind != "" && !slices.Contains(kinds[directory], kind) {
			kinds[directory] = append(kinds[directory], kind)
		}
	}
	names := make([]string, 0, len(kinds))
	for name := range kinds {
		names = append(names, name)
	}
	slices.SortFunc(names, comparePaths)
	source := Source{Dockerfiles: dockerfiles}
	for _, name := range names {
		source.Folders = append(source.Folders, Folder{Path: name, Kinds: kinds[name]})
	}
	return source
}

// ExposedPort は、Dockerfile の最後の EXPOSE の、最初の TCP のポートを返す(数字で書かれた EXPOSE が無ければ 0)。画面の「どのポートで待ち受けていますか?」の初期値に使う。
func ExposedPort(dockerfile string) int {
	port := 0
	for _, line := range strings.Split(dockerfile, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "EXPOSE") {
			continue
		}
		// 「8080/tcp」は番号にする。UDP と変数は、使わない。
		number, protocol, _ := strings.Cut(fields[1], "/")
		value, parseError := strconv.Atoi(number)
		if parseError != nil || value < 1 || value > 65535 || strings.EqualFold(protocol, "udp") {
			continue
		}
		port = value
	}
	return port
}
