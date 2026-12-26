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
		func(input *Input) { input.Port = 70000 },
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
