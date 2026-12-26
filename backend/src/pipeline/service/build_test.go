package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// TestStepSpec_秘密の値はそのstepにだけ入る は、step の Spec が、その step の spec の値だけを持ち、共有でないボリュームと、ポートを外すことを確かめる。
func TestStepSpec_秘密の値はそのstepにだけ入る(test *testing.T) {
	first := runtime.SpecInput{Image: "a:1", Env: []runtime.EnvVarInput{{Name: "TOKEN", Value: "secret-of-first", Secret: true}},
		Ports:  []runtime.Port{{Name: "http", Port: 80, Protocol: "http"}},
		Mounts: []runtime.Mount{{Path: "/data"}, {Path: "/private"}}}
	second := runtime.SpecInput{Image: "b:1"}
	step := model.Step{Command: "echo 'a b'", CPUMillis: 100, MemoryMB: 128, Retries: 0, TimeoutSeconds: 30, Volumes: map[string]string{"/data": "shared", "/private": "own"}}
	shared := map[string]bool{"shared": true}

	built, buildError := stepSpec(step, first, shared)
	if buildError != nil {
		test.Fatal(buildError)
	}
	if len(built.Ports) != 0 || len(built.Mounts) != 1 || built.Mounts[0].Volume != "shared" || *built.Retries != 0 || built.Command[1] != "a b" {
		test.Fatalf("Spec が違います: %+v", built)
	}
	other, buildError := stepSpec(step, second, shared)
	if buildError != nil {
		test.Fatal(buildError)
	}
	encoded, _ := json.Marshal(other)
	if strings.Contains(string(encoded), "secret-of-first") {
		test.Fatal("他の step の秘密の値が入っています")
	}
}
