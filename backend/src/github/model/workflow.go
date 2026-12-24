package model

import (
	_ "embed"
	"errors"
	"regexp"
	"slices"
	"strings"
)

// ManagedMarker は、この PaaS が作った workflow であることを示す、先頭の印。これで始まるファイルだけを上書きする。
const ManagedMarker = "# launchs-managed:"

// RequestMarker は、workflow の末尾に足す、依頼ごとの印の先頭。内容が必ず変わるので、commit が起きて、push のビルドが始まる。
const RequestMarker = "# launchs-request: "

// workflowDirectory は、workflow を置くフォルダー。
const workflowDirectory = ".github/workflows/"

// workflowTemplate は、差し込む workflow の雛形。
//
//go:embed workflow_template.yml
var workflowTemplate string

// BuildMethod は、イメージの作り方。
type BuildMethod string

const (
	// BuildMethodDockerfile は、Dockerfile を使う。
	BuildMethodDockerfile BuildMethod = "dockerfile"
	// BuildMethodRailpack は、Railpack に自動で判定させる。
	BuildMethodRailpack BuildMethod = "railpack"
)

// ErrInvalidBuildChoice は、ビルドの選択が、リポジトリの実際の構成に合わないときのエラー。
var ErrInvalidBuildChoice = errors.New("ビルドの方法の選択が、リポジトリの中身と合いません")

// ErrInvalidBranch は、ブランチ名が workflow に安全に入れられない形のとき。
var ErrInvalidBranch = errors.New("ブランチの名前は、英数字と . _ / - @ だけにしてください")

// safePathPattern は、workflow に埋め込んでも安全なパスの文字(引用符、$、改行、# などは含めない)。
var safePathPattern = regexp.MustCompile(`^[A-Za-z0-9._@+/ -]+$`)

// safeBranchPattern は、workflow の文字列に埋め込めるブランチ名の文字。branches の指定でパターンと解釈される文字(* ? [ ] ! +)と、引用符、$、制御文字を含まない。
var safeBranchPattern = regexp.MustCompile(`^[A-Za-z0-9._@/-]+$`)

// notifyURLPattern は、workflow に埋め込んでも安全な、知らせ先の URL の形(https のオリジンだけ)。
var notifyURLPattern = regexp.MustCompile(`^https://[A-Za-z0-9.-]+(:[0-9]+)?$`)

// idTokenPermission は、OIDC の token を求めるための権限。
const idTokenPermission = "      id-token: write\n"

// notifyStep は、ビルドの終わり(失敗も含む)を、秘密を置かずに、GitHub が署名した token を添えて知らせる工程。
// 知らせに失敗しても、ビルドは失敗にしない(見回りでも気づく)。
const notifyStep = `      - name: notify
        if: always()
        continue-on-error: true
        env:
          LAUNCHS_URL: '__NOTIFY_URL__'
        run: |
          token="$(curl -fsS --max-time 20 -H "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=${LAUNCHS_URL}" | jq -r .value)"
          curl -fsS --max-time 20 -X POST -H "Authorization: Bearer ${token}" "${LAUNCHS_URL}/api/v1/github/hooks/build"
`

// TreeEntry は、リポジトリの構成の 1 項目。
type TreeEntry struct {
	// Path は、リポジトリの直下からのパス。
	Path string `json:"path"`
	// Type は、blob(ファイル)か tree(フォルダー)。
	Type string `json:"type"`
}

// BuildChoice は、利用者が選んだ、ビルドの方法。
type BuildChoice struct {
	// Method は、作り方。
	Method BuildMethod
	// Context は、ビルドするフォルダー(直下は ".")。
	Context string
	// Dockerfile は、Method が Dockerfile のときの、ファイルのパス。
	Dockerfile string
	// NotifyURL は、ビルドの終わりを知らせる、この PaaS の公開 URL。空なら、知らせの工程を入れない。
	NotifyURL string
}

// WorkflowFile は、差し込む workflow のファイル名(<ID>-launchs.yml)。
func WorkflowFile(instanceID string) string { return instanceID + "-launchs.yml" }

// WorkflowPath は、差し込む workflow のリポジトリの中のパス。
func WorkflowPath(instanceID string) string { return workflowDirectory + WorkflowFile(instanceID) }

// ValidBranch は、ブランチ名が workflow に安全に入れられる形か(git のブランチ名として不正な形も断る)。
func ValidBranch(branch string) bool {
	if branch == "" || len(branch) > 200 || !safeBranchPattern.MatchString(branch) {
		return false
	}
	return !strings.HasPrefix(branch, "-") && !strings.HasPrefix(branch, "/") && !strings.HasSuffix(branch, "/") && !strings.HasSuffix(branch, ".") &&
		!strings.HasSuffix(branch, ".lock") && !strings.Contains(branch, "..") && !strings.Contains(branch, "//") && !strings.Contains(branch, "@{")
}

// containsPath は、指定の種類の項目に、そのパスがあるか。
func containsPath(entries []TreeEntry, entryType string, path string) bool {
	return slices.ContainsFunc(entries, func(entry TreeEntry) bool { return entry.Type == entryType && entry.Path == path })
}

// RenderWorkflow は、選択を確かめて、差し込む workflow を作る。
// 利用者の入力(ブランチ、フォルダー、Dockerfile)は、YAML とシェルに差し込まれるので、使える文字を絞り、フォルダーと Dockerfile は、
// 画面の値を信用せず、リポジトリの実際の構成(entries)にあるものだけを通す。
func RenderWorkflow(branch string, entries []TreeEntry, choice BuildChoice) (string, error) {
	if !ValidBranch(branch) {
		return "", ErrInvalidBranch
	}
	buildContext := "."
	if choice.Context != "." {
		if !safePathPattern.MatchString(choice.Context) || !containsPath(entries, "tree", choice.Context) {
			return "", ErrInvalidBuildChoice
		}
		// "./" で始めて、コマンドのオプションと解釈されないようにする。
		buildContext = "./" + choice.Context
	}
	dockerfile := ""
	switch choice.Method {
	case BuildMethodRailpack:
		// Railpack は、Dockerfile を使わない。
	case BuildMethodDockerfile:
		if !safePathPattern.MatchString(choice.Dockerfile) || !containsPath(entries, "blob", choice.Dockerfile) {
			return "", ErrInvalidBuildChoice
		}
		dockerfile = "./" + choice.Dockerfile
	default:
		return "", ErrInvalidBuildChoice
	}
	permission, notify := "", ""
	if choice.NotifyURL != "" {
		if !notifyURLPattern.MatchString(choice.NotifyURL) {
			return "", ErrInvalidBuildChoice
		}
		permission, notify = idTokenPermission, strings.ReplaceAll(notifyStep, "__NOTIFY_URL__", choice.NotifyURL)
	}
	// 1 回の走査で置き換えるので、埋め込んだ値が、さらに置き換わることはない。
	replacer := strings.NewReplacer("__BRANCH__", branch, "__METHOD__", string(choice.Method), "__CONTEXT__", buildContext, "__DOCKERFILE__", dockerfile,
		"__ID_TOKEN_PERMISSION__", permission, "__NOTIFY_STEP__", notify)
	return replacer.Replace(workflowTemplate), nil
}
