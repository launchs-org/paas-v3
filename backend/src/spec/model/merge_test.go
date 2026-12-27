package model

import (
	"slices"
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// ワークロードで変えた項目は残り、変えていない項目は新しい版になる。
func TestMerge_上書きを残す(test *testing.T) {
	env := func(name string, value string) runtime.EnvVarInput {
		return runtime.EnvVarInput{Name: name, Value: value, Secret: true}
	}
	web := runtime.Port{Name: "http", Port: 8080, Protocol: "http"}
	admin := runtime.Port{Name: "admin", Port: 9000, Protocol: "tcp"}
	base := runtime.SpecInput{Image: "app:1", Env: []runtime.EnvVarInput{env("LOG", "info"), env("API", "a"), env("OLD", "1"), env("REMOVED", "1")}, Ports: []runtime.Port{web}, Mounts: []runtime.Mount{{Path: "/data"}}}
	current := runtime.SpecInput{Image: "app:1", Resources: &runtime.Resources{CPUMillis: 500}, Env: []runtime.EnvVarInput{env("LOG", "error"), env("API", "a"), env("OLD", "1"), env("MINE", "x")},
		Ports: []runtime.Port{web, admin}, Mounts: []runtime.Mount{{Volume: "v", Path: "/data"}, {Volume: "w", Path: "/extra"}}}
	next := runtime.SpecInput{Image: "app:2", Env: []runtime.EnvVarInput{env("LOG", "debug"), env("API", "b"), env("REMOVED", "1")}, Ports: []runtime.Port{{Name: "http", Port: 3000, Protocol: "http"}}, Mounts: []runtime.Mount{{Path: "/data"}, {Path: "/new"}}}

	got := Merge(base, current, next)

	values := map[string]string{}
	for _, item := range got.Env {
		values[item.Name] = item.Value
	}
	// LOG は上書き、API は版に従う、OLD は版から消えた、REMOVED はワークロードで消した、MINE は足した。
	if len(values) != 3 || values["LOG"] != "error" || values["API"] != "b" || values["MINE"] != "x" {
		test.Errorf("環境変数が違います: %v", values)
	}
	if got.Image != "app:2" || got.Resources.CPUMillis != 500 || !slices.Equal(got.Ports, []runtime.Port{{Name: "http", Port: 3000, Protocol: "http"}, admin}) {
		test.Errorf("イメージ、大きさ、ポートが違います: %+v", got)
	}
	if len(got.Mounts) != 2 || got.Mounts[0].Volume != "v" || got.Mounts[1].Volume != "w" {
		test.Errorf("ボリュームが違います: %+v", got.Mounts)
	}
	if overrides := Diff(base, current); !slices.Equal(overrides.Env, []string{"LOG", "MINE"}) || !slices.Equal(overrides.Ports, []string{"admin"}) || overrides.Command {
		test.Errorf("上書きの一覧が違います: %+v", overrides)
	}
}
