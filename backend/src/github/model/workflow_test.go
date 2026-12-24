package model_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/src/github/model"
)

// sampleEntries は、試験用のリポジトリの構成。
func sampleEntries() []model.TreeEntry {
	return []model.TreeEntry{
		{Path: "Dockerfile", Type: "blob"}, {Path: "frontend", Type: "tree"}, {Path: "frontend/Dockerfile", Type: "blob"}, {Path: "frontend/package.json", Type: "blob"},
		{Path: "with space", Type: "tree"}, {Path: "with space/Dockerfile", Type: "blob"},
	}
}

func TestRenderWorkflow(test *testing.T) {
	cases := []struct {
		name    string
		branch  string
		choice  model.BuildChoice
		wantErr error
		want    []string
	}{
		{"直下の Dockerfile", "main", model.BuildChoice{Method: model.BuildMethodDockerfile, Context: ".", Dockerfile: "Dockerfile"}, nil,
			[]string{"branches: [\"main\"]", "BUILD_METHOD: 'dockerfile'", "BUILD_CONTEXT: '.'", "DOCKERFILE: './Dockerfile'"}},
		{"フォルダーと Dockerfile", "release/1.0", model.BuildChoice{Method: model.BuildMethodDockerfile, Context: "frontend", Dockerfile: "frontend/Dockerfile"}, nil,
			[]string{"branches: [\"release/1.0\"]", "BUILD_CONTEXT: './frontend'", "DOCKERFILE: './frontend/Dockerfile'"}},
		{"Railpack", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "frontend"}, nil, []string{"BUILD_METHOD: 'railpack'", "DOCKERFILE: ''"}},
		{"空白を含むフォルダー", "main", model.BuildChoice{Method: model.BuildMethodDockerfile, Context: "with space", Dockerfile: "with space/Dockerfile"}, nil, []string{"BUILD_CONTEXT: './with space'"}},
		{"知らせ先つき", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: ".", NotifyURL: "https://paas.example.com"}, nil,
			[]string{"id-token: write", "LAUNCHS_URL: 'https://paas.example.com'", "/api/v1/github/hooks/build"}},
		{"知らせ先が無ければ権限も工程も無い", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, nil, nil},
		{"構成に無いフォルダー", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "backend"}, model.ErrInvalidBuildChoice, nil},
		{"構成に無い Dockerfile", "main", model.BuildChoice{Method: model.BuildMethodDockerfile, Context: ".", Dockerfile: "Other"}, model.ErrInvalidBuildChoice, nil},
		{"フォルダーはファイルではない", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "Dockerfile"}, model.ErrInvalidBuildChoice, nil},
		{"知らない作り方", "main", model.BuildChoice{Method: "buildpack", Context: "."}, model.ErrInvalidBuildChoice, nil},
		{"フォルダーに引用符", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "a'b"}, model.ErrInvalidBuildChoice, nil},
		{"フォルダーに $()", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "$(id)"}, model.ErrInvalidBuildChoice, nil},
		{"知らせ先が http", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: ".", NotifyURL: "http://paas.example.com"}, model.ErrInvalidBuildChoice, nil},
		{"知らせ先に引用符", "main", model.BuildChoice{Method: model.BuildMethodRailpack, Context: ".", NotifyURL: "https://a.com'; id #"}, model.ErrInvalidBuildChoice, nil},
		{"ブランチに引用符", "ma\"in", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, model.ErrInvalidBranch, nil},
		{"ブランチに改行", "main\nrun: id", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, model.ErrInvalidBranch, nil},
		{"ブランチに式", "${{ github.token }}", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, model.ErrInvalidBranch, nil},
		{"ブランチにワイルドカード", "release/*", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, model.ErrInvalidBranch, nil},
		{"ブランチが空", "", model.BuildChoice{Method: model.BuildMethodRailpack, Context: "."}, model.ErrInvalidBranch, nil},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			content, renderError := model.RenderWorkflow(testCase.branch, sampleEntries(), testCase.choice)
			if !errors.Is(renderError, testCase.wantErr) {
				test.Fatalf("エラーが違います: %v(期待 %v)", renderError, testCase.wantErr)
			}
			if renderError != nil {
				return
			}
			if !strings.HasPrefix(content, model.ManagedMarker) {
				test.Fatalf("先頭が印ではありません")
			}
			for _, want := range testCase.want {
				if !strings.Contains(content, want) {
					test.Errorf("%q を含むはずです", want)
				}
			}
			if testCase.choice.NotifyURL == "" && (strings.Contains(content, "id-token") || strings.Contains(content, "notify")) {
				test.Errorf("知らせ先が無いのに、権限か工程があります")
			}
			if strings.Contains(content, "__") {
				test.Errorf("置き換え忘れがあります")
			}
		})
	}
}

func TestValidBranch(test *testing.T) {
	for branch, want := range map[string]bool{"main": true, "feature/x-1": true, "v1.2.3": true, "user@x": true, "-rf": false, "a..b": false, "a//b": false, "a.lock": false,
		"a b": false, "a;b": false, "a`b": false, "a$b": false, "": false, "日本語": false, "a@{b": false, "/a": false, "a/": false} {
		if got := model.ValidBranch(branch); got != want {
			test.Errorf("%q: %v を期待しましたが %v でした", branch, want, got)
		}
	}
}

func TestManagedBranch(test *testing.T) {
	cases := []struct {
		name   string
		claims model.ActionsClaims
		want   string
		ok     bool
	}{
		{"正しい", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/inst-launchs.yml@refs/heads/main", Ref: "refs/heads/main"}, "main", true},
		{"ブランチに / がある", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/inst-launchs.yml@refs/heads/feature/x", Ref: "refs/heads/feature/x"}, "feature/x", true},
		{"別の workflow", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/ci.yml@refs/heads/main", Ref: "refs/heads/main"}, "", false},
		{"別の PaaS の workflow", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/other-launchs.yml@refs/heads/main", Ref: "refs/heads/main"}, "", false},
		{"ref が workflow の ref と違う", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/inst-launchs.yml@refs/heads/main", Ref: "refs/heads/dev"}, "", false},
		{"タグ", model.ActionsClaims{WorkflowRef: "o/r/.github/workflows/inst-launchs.yml@refs/tags/v1", Ref: "refs/tags/v1"}, "", false},
		{"パスの前に余計な階層", model.ActionsClaims{WorkflowRef: "o/r/x/.github/workflows/inst-launchs.yml@refs/heads/main", Ref: "refs/heads/main"}, "", false},
		{"空", model.ActionsClaims{}, "", false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			branch, ok := testCase.claims.ManagedBranch("inst")
			if branch != testCase.want || ok != testCase.ok {
				test.Fatalf("(%q, %v) を期待しましたが (%q, %v) でした", testCase.want, testCase.ok, branch, ok)
			}
		})
	}
}
