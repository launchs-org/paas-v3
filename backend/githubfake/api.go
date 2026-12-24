package githubfake

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// loginOf は、Authorization の token から、GitHub のアカウント名を返す(無効なら空)。
func (fake *Fake) loginOf(request *http.Request) string {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	if !found {
		return ""
	}
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.revoked[token] {
		return ""
	}
	return fake.tokens[token]
}

// visible は、アカウントに見えるリポジトリか。
func (repo *Repo) visible(login string) bool { return slices.Contains(repo.Logins, login) }

// repoJSON は、リポジトリの応答。
func repoJSON(repo *Repo) map[string]any {
	return map[string]any{"id": repo.ID, "full_name": repo.FullName, "default_branch": repo.DefaultBranch, "private": repo.Private, "archived": repo.Archived,
		"permissions": map[string]bool{"push": !repo.ReadOnly}}
}

// api は、REST API をさばく。
func (fake *Fake) api(writer http.ResponseWriter, request *http.Request) {
	path := request.URL.Path
	// 許可の取り消しだけは、OAuth App の ID と秘密の Basic 認証。
	if request.Method == http.MethodDelete && strings.HasPrefix(path, "/applications/") && strings.HasSuffix(path, "/grant") {
		fake.revoke(writer, request)
		return
	}
	login := fake.loginOf(request)
	if login == "" {
		writeJSON(writer, http.StatusUnauthorized, map[string]string{"message": "Bad credentials"})
		return
	}
	if path == "/user" {
		writeJSON(writer, http.StatusOK, map[string]string{"login": login})
		return
	}
	if path == "/user/repos" {
		fake.listRepos(writer, request, login)
		return
	}
	parts := strings.Split(strings.TrimPrefix(path, "/repos/"), "/")
	if !strings.HasPrefix(path, "/repos/") || len(parts) < 3 {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	fullName := parts[0] + "/" + parts[1]
	fake.mutex.Lock()
	repo, found := fake.repos[fullName]
	fake.mutex.Unlock()
	if !found || !repo.visible(login) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}
	fake.repoAPI(writer, request, repo, parts[2:])
}

// revoke は、許可を取り消す(その許可の token は、すべて無効になる)。
func (fake *Fake) revoke(writer http.ResponseWriter, request *http.Request) {
	user, secret, _ := request.BasicAuth()
	if user != fake.clientID || secret != fake.clientSecret {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}
	var body struct {
		AccessToken string `json:"access_token"`
	}
	data, _ := io.ReadAll(request.Body)
	_ = json.Unmarshal(data, &body) // 形が違えば、何も取り消さない
	fake.mutex.Lock()
	fake.revoked[body.AccessToken] = true
	fake.mutex.Unlock()
	writer.WriteHeader(http.StatusNoContent)
}

// listRepos は、アカウントに見えるリポジトリを返す(公開のものだけ)。
func (fake *Fake) listRepos(writer http.ResponseWriter, request *http.Request, login string) {
	fake.mutex.Lock()
	var names []string
	for name, repo := range fake.repos {
		if repo.visible(login) && (!repo.Private || request.URL.Query().Get("visibility") != "public") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	items := []map[string]any{}
	for _, name := range names {
		items = append(items, repoJSON(fake.repos[name]))
	}
	fake.mutex.Unlock()
	if request.URL.Query().Get("page") != "" && request.URL.Query().Get("page") != "1" {
		items = []map[string]any{}
	}
	writeJSON(writer, http.StatusOK, items)
}

// repoAPI は、リポジトリの下の API をさばく。
func (fake *Fake) repoAPI(writer http.ResponseWriter, request *http.Request, repo *Repo, parts []string) {
	switch {
	case parts[0] == "branches" && len(parts) == 1:
		fake.branches(writer, repo)
	case parts[0] == "git" && len(parts) >= 3 && parts[1] == "trees":
		fake.tree(writer, repo, strings.Join(parts[2:], "/"))
	case parts[0] == "contents":
		fake.contents(writer, request, repo, strings.Join(parts[1:], "/"))
	case parts[0] == "actions" && len(parts) == 4 && parts[1] == "workflows" && parts[3] == "runs":
		fake.listRuns(writer, request, repo)
	case parts[0] == "actions" && len(parts) == 4 && parts[1] == "runs" && parts[3] == "jobs":
		fake.jobs(writer, repo, parts[2])
	default:
		writer.WriteHeader(http.StatusNotFound)
	}
}

// tree は、ブランチの構成を返す。
func (fake *Fake) tree(writer http.ResponseWriter, repo *Repo, branch string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	files, found := repo.Branches[branch]
	if !found {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}
	seen := map[string]bool{}
	var entries []map[string]string
	for file := range files {
		segments := strings.Split(file, "/")
		for index := 1; index < len(segments); index++ {
			directory := strings.Join(segments[:index], "/")
			if !seen[directory] {
				seen[directory] = true
				entries = append(entries, map[string]string{"path": directory, "type": "tree"})
			}
		}
		entries = append(entries, map[string]string{"path": file, "type": "blob"})
	}
	sort.Slice(entries, func(left int, right int) bool { return entries[left]["path"] < entries[right]["path"] })
	writeJSON(writer, http.StatusOK, map[string]any{"tree": entries, "truncated": false})
}

// contents は、ファイルの読み出しと、workflow の書き込みをさばく。
func (fake *Fake) contents(writer http.ResponseWriter, request *http.Request, repo *Repo, filePath string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if request.Method == http.MethodPut {
		fake.putContents(writer, request, repo, filePath)
		return
	}
	files, found := repo.Branches[request.URL.Query().Get("ref")]
	content, exists := files[filePath]
	if !found || !exists {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"sha": "blob-" + strconv.Itoa(len(content)), "content": base64.StdEncoding.EncodeToString([]byte(content)), "encoding": "base64"})
}

// putContents は、ファイルを書き込む(commit を 1 つ記録する)。同じファイルを更新するときは、sha が要る。
func (fake *Fake) putContents(writer http.ResponseWriter, request *http.Request, repo *Repo, filePath string) {
	if repo.ReadOnly {
		writer.WriteHeader(http.StatusForbidden)
		return
	}
	var body struct {
		Content string            `json:"content"`
		Branch  string            `json:"branch"`
		SHA     string            `json:"sha"`
		Author  map[string]string `json:"author"`
	}
	data, _ := io.ReadAll(request.Body)
	if decodeError := json.Unmarshal(data, &body); decodeError != nil {
		writer.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	files, found := repo.Branches[body.Branch]
	if !found {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	decoded, _ := base64.StdEncoding.DecodeString(body.Content)
	if _, exists := files[filePath]; exists && body.SHA == "" {
		writer.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	files[filePath] = string(decoded)
	fake.commits = append(fake.commits, Commit{Repo: repo.FullName, Branch: body.Branch, Path: filePath, Content: string(decoded), Author: body.Author["name"]})
	writeJSON(writer, http.StatusOK, map[string]any{"commit": map[string]string{"sha": "commit"}})
}

// listRuns は、実行の一覧を、ブランチで絞って返す。
func (fake *Fake) listRuns(writer http.ResponseWriter, request *http.Request, repo *Repo) {
	branch := request.URL.Query().Get("branch")
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	items := []map[string]any{}
	for _, run := range fake.runs[repo.FullName] {
		if branch != "" && run.Branch != branch {
			continue
		}
		items = append(items, map[string]any{"id": run.ID, "status": run.Status, "conclusion": run.Conclusion, "head_sha": run.SHA,
			"html_url": "https://github.example/" + repo.FullName + "/actions/runs/" + strconv.FormatInt(run.ID, 10), "created_at": run.CreatedAt.Format("2006-01-02T15:04:05Z")})
	}
	writeJSON(writer, http.StatusOK, map[string]any{"workflow_runs": items})
}

// jobs は、実行の工程を返す。
func (fake *Fake) jobs(writer http.ResponseWriter, repo *Repo, runID string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, run := range fake.runs[repo.FullName] {
		if strconv.FormatInt(run.ID, 10) == runID {
			writeJSON(writer, http.StatusOK, map[string]any{"jobs": []map[string]any{{"steps": run.Steps}}})
			return
		}
	}
	writer.WriteHeader(http.StatusNotFound)
}

// branches は、ブランチの一覧を返す。
func (fake *Fake) branches(writer http.ResponseWriter, repo *Repo) {
	fake.mutex.Lock()
	names := []map[string]string{}
	for name := range repo.Branches {
		names = append(names, map[string]string{"name": name})
	}
	fake.mutex.Unlock()
	sort.Slice(names, func(left int, right int) bool { return names[left]["name"] < names[right]["name"] })
	writeJSON(writer, http.StatusOK, names)
}
