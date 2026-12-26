package model

import (
	"strings"
	"testing"
	"time"
)

// TestNew は、受け付ける URL とパスを確かめる。
func TestNew(test *testing.T) {
	build, err := New(Input{Name: "app", URL: "https://github.com/octo/My.App.git"})
	if err != nil || build.Repository != "octo/My.App" || build.Branch != "main" || build.Context != "." || build.Dockerfile != "Dockerfile" {
		test.Fatalf("%+v %v", build, err)
	}
	base := Input{Name: "app", URL: "https://github.com/octo/app"}
	bad := []func(input *Input){
		func(input *Input) { input.URL = "http://github.com/octo/app" },
		func(input *Input) { input.URL = "https://example.com/octo/app" },
		func(input *Input) { input.URL = "https://user:token@github.com/octo/app" },
		func(input *Input) { input.URL = "https://github.com/octo/app/tree/main" },
		func(input *Input) { input.URL = "https://github.com/octo/.." },
		func(input *Input) { input.Name = "App" },
		func(input *Input) { input.Branch = "--upload-pack=x" },
		func(input *Input) { input.Branch = "a b" },
		func(input *Input) { input.Context = "../x" },
		func(input *Input) { input.Context = "/etc" },
		func(input *Input) { input.Dockerfile = "a/../../x" },
		func(input *Input) { input.Ports = []Port{{Name: "http", Port: 70000, Protocol: "http"}} },
	}
	for index, change := range bad {
		input := base
		change(&input)
		if _, err := New(input); err == nil {
			test.Fatalf("%d 番目が通りました: %+v", index, input)
		}
	}
}

// TestDigest は、output の形を確かめる。
func TestDigest(test *testing.T) {
	digest := "sha256:" + strings.Repeat("a", 64)
	if got, ok := Digest(digest + " " + strings.Repeat("b", 40) + "\n"); !ok || got != digest {
		test.Fatal(got)
	}
	for _, output := range []string{"", digest, "sha256:short " + strings.Repeat("b", 40), "x " + digest} {
		if _, ok := Digest(output); ok {
			test.Fatal(output)
		}
	}
}

// TestBuild_反映の失敗は間隔を延ばして上限であきらめる は、やり直しの時刻と回数の上限、新しい実行で数え直すことを確かめる。
func TestBuild_反映の失敗は間隔を延ばして上限であきらめる(test *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var build Build
	for attempt := 1; attempt < MaxPublishAttempts; attempt++ {
		build.FailPublish("run-1", "失敗", now)
		if want := now.Add(30 * time.Second << (attempt - 1)); build.PublishedRunID != "" || !build.PublishRetryAt.Equal(want) {
			test.Fatalf("%d 回目: %+v", attempt, build)
		}
	}
	build.FailPublish("run-1", "失敗", now)
	if build.PublishedRunID != "run-1" || build.PublishError == "" {
		test.Fatalf("あきらめていません: %+v", build)
	}
	build.FailPublish("run-2", "失敗", now)
	if build.PublishAttempts != 1 || build.PublishedRunID != "run-1" {
		test.Fatalf("新しい実行は数え直すはずです: %+v", build)
	}
}

// TestNew_組み立て方 は、省くと Dockerfile、Railpack では Dockerfile の指定を見ない、知らない値は断ることを確かめる。
func TestNew_組み立て方(test *testing.T) {
	base := Input{Name: "app", URL: "https://github.com/octo/app"}
	if build, err := New(base); err != nil || build.Method != MethodDockerfile {
		test.Fatalf("%+v %v", build, err)
	}
	railpack := base
	railpack.Method, railpack.Dockerfile = MethodRailpack, "../ignored"
	if build, err := New(railpack); err != nil || build.Method != MethodRailpack || build.Dockerfile != "Dockerfile" {
		test.Fatalf("%+v %v", build, err)
	}
	unknown := base
	unknown.Method = "nix"
	if _, err := New(unknown); err == nil {
		test.Fatal("知らない組み立て方が通りました")
	}
}

// TestNew_サービスと公開 は、サービスの重複と、公開に http が要ることを確かめる。
func TestNew_サービスと公開(test *testing.T) {
	web := Port{Name: "web", Port: 3000, Protocol: "http"}
	cases := map[string]struct {
		ports   []Port
		publish bool
		ok      bool
	}{
		"公開できる":       {[]Port{web}, true, true},
		"公開しなければ空でよい": {nil, false, true},
		"httpが無い":     {[]Port{{Name: "db", Port: 5432, Protocol: "tcp"}}, true, false},
		"名前の重複":       {[]Port{web, {Name: "web", Port: 3001, Protocol: "http"}}, false, false},
		"ポートの重複":      {[]Port{web, {Name: "api", Port: 3000, Protocol: "tcp"}}, false, false},
		"udpは同じ番号でよい": {[]Port{web, {Name: "quic", Port: 3000, Protocol: "udp"}}, false, true},
		"知らない種類":      {[]Port{{Name: "web", Port: 80, Protocol: "grpc"}}, false, false},
		"名前の形が違う":     {[]Port{{Name: "Web", Port: 80, Protocol: "http"}}, false, false},
	}
	for name, testCase := range cases {
		_, err := New(Input{Name: "web", URL: "https://github.com/octo/web", Ports: testCase.ports, Publish: testCase.publish})
		if (err == nil) != testCase.ok {
			test.Errorf("%s: %v", name, err)
		}
	}
}

// TestNew_追加の名前 は、公開 URL の名前にできないものを、登録のときに断ることを確かめる。
func TestNew_追加の名前(test *testing.T) {
	base := Input{Name: "web", URL: "https://github.com/octo/web", Publish: true, Ports: []Port{{Name: "web", Port: 3000, Protocol: "http"}}}
	cases := map[string]bool{"": true, "shop-1": true, "1shop": false, "Shop": false, "shop-": false, strings.Repeat("a", 40): true, strings.Repeat("a", 41): false}
	for alias, ok := range cases {
		input := base
		input.Alias = alias
		if _, err := New(input); (err == nil) != ok {
			test.Errorf("%q: %v", alias, err)
		}
	}
}

// TestBuild_ListenPort は、PORT を知らせるのは、Railpack で、http のサービスがあるときだけで、最初の http の番号であることを確かめる。
func TestBuild_ListenPort(test *testing.T) {
	ports := []Port{{Name: "db", Port: 5432, Protocol: "tcp"}, {Name: "web", Port: 3000, Protocol: "http"}, {Name: "api", Port: 4000, Protocol: "http"}}
	if port, ok := (Build{Method: MethodRailpack, Ports: ports}).ListenPort(); !ok || port != "3000" {
		test.Fatal(port, ok)
	}
	for _, build := range []Build{{Method: MethodDockerfile, Ports: ports}, {Method: MethodRailpack, Ports: ports[:1]}} {
		if port, ok := build.ListenPort(); ok {
			test.Fatal(port)
		}
	}
}
