package model_test

import (
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// TestValidateName は、名前の形を確かめる。
func TestValidateName(test *testing.T) {
	cases := []struct {
		name string
		in   string
		ok   bool
	}{
		{"小文字と数字", "web-1", true},
		{"大文字", "Web", false},
		{"数字で始まる", "1web", false},
		{"ハイフンで終わる", "web-", false},
		{"空", "", false},
		{"長すぎる", "a123456789012345678901234567890123456789012345678901234567890123", false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if (model.ValidateName(testCase.in) == nil) != testCase.ok {
				test.Fatalf("結果が違います: %q", testCase.in)
			}
		})
	}
}

// TestNewShape は、CPU、メモリ、台数の範囲を確かめる。
func TestNewShape(test *testing.T) {
	cases := []struct {
		name               string
		cpu, memory, count int
		ok                 bool
	}{
		{"既定", 250, 256, 1, true},
		{"medium", 500, 512, 0, true},
		{"large", 1000, 1024, 5, true},
		{"種類に無い CPU", 300, 256, 1, false},
		{"種類に無いメモリ", 250, 128, 1, false},
		{"CPU とメモリの組み合わせが違う", 250, 1024, 1, false},
		{"台数が多すぎる", 250, 256, 6, false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, shapeError := model.NewShape(testCase.cpu, testCase.memory, testCase.count)
			if (shapeError == nil) != testCase.ok {
				test.Fatalf("結果が違います: %v", shapeError)
			}
		})
	}
}

// TestSpecChange_秘密の値は残る は、値を送らなかった秘密の環境変数が、今の値のまま残ることを確かめる。
func TestSpecChange_秘密の値は残る(test *testing.T) {
	spec := runtime.SpecInput{Image: "nginx", Resources: &runtime.Resources{CPUMillis: 250, MemoryMiB: 256},
		Env: []runtime.EnvVarInput{{Name: "PASSWORD", Value: "old-secret", Secret: true}, {Name: "MODE", Value: "a"}}}
	newMode := "b"
	change := model.SpecChange{Env: &[]model.EnvPatch{{Name: "PASSWORD", Secret: true}, {Name: "MODE", Value: &newMode}}}
	if applyError := change.Apply(&spec); applyError != nil {
		test.Fatal(applyError)
	}
	values := map[string]string{}
	for _, env := range spec.Env {
		values[env.Name] = env.Value
	}
	if values["PASSWORD"] != "old-secret" || values["MODE"] != "b" {
		test.Fatalf("値が違います: %v", values)
	}
}

// TestSpecChange_送らない項目は変えない は、nil の項目が元のままであることを確かめる。
func TestSpecChange_送らない項目は変えない(test *testing.T) {
	spec := runtime.SpecInput{Image: "nginx:1", Resources: &runtime.Resources{CPUMillis: 250, MemoryMiB: 256}}
	image := "nginx:2"
	if applyError := (model.SpecChange{Image: &image}).Apply(&spec); applyError != nil {
		test.Fatal(applyError)
	}
	if spec.Image != "nginx:2" || spec.Resources.CPUMillis != 250 {
		test.Fatalf("変わり方が違います: %+v", spec)
	}
}

// TestDisplayStatus_Explain は、状態の言い換えと、理由の説明に、空の物が無いことを確かめる。
func TestDisplayStatus_Explain(test *testing.T) {
	for runtimeStatus, want := range map[string]string{"progressing": "preparing", "running": "running", "stopped": "stopped", "deleting": "deleting"} {
		if got := model.DisplayStatus(runtimeStatus); got != want {
			test.Errorf("%s: %s ではなく %s", runtimeStatus, want, got)
		}
	}
	if problem := model.Explain("ImagePullBackOff"); problem.Title == "" {
		test.Error("説明の見出しがありません")
	}
	if problem := model.Explain("unknown_code_xyz"); problem.Title == "" {
		test.Error("知らない理由にも、既定の説明が要ります")
	}
}
