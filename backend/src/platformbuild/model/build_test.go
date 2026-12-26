package model

import (
	"strings"
	"testing"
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
