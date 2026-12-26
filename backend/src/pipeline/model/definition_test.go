package model_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/pipeline/model"
)

// step は、正しい step を作る。
func step(name string) model.Step {
	return model.Step{Name: name, SpecID: "spec", Command: "echo 1"}
}

// TestPipeline_定義の検証 は、step の数、名前の重複と長さ、作業用の領域の指定を確かめる。
func TestPipeline_定義の検証(test *testing.T) {
	steps := func(count int) []model.Step {
		var list []model.Step
		for index := range count {
			list = append(list, step(fmt.Sprintf("s%d", index)))
		}
		return list
	}
	long := strings.Repeat("a", 30)
	cases := map[string]struct {
		input model.Input
		ok    bool
	}{
		"1 個":           {model.Input{Name: "p", Steps: steps(1)}, true},
		"20 個":          {model.Input{Name: "p", Steps: steps(20)}, true},
		"0 個":           {model.Input{Name: "p"}, false},
		"21 個":          {model.Input{Name: "p", Steps: steps(21)}, false},
		"名前の重複":         {model.Input{Name: "p", Steps: []model.Step{step("a"), step("a")}}, false},
		"名前の形":          {model.Input{Name: "P_1", Steps: steps(1)}, false},
		"step の名前の形":    {model.Input{Name: "p", Steps: []model.Step{step("-a")}}, false},
		"合わせて 55 文字":    {model.Input{Name: long, Steps: []model.Step{step(strings.Repeat("b", 25))}}, true},
		"合わせて 56 文字":    {model.Input{Name: long, Steps: []model.Step{step(strings.Repeat("b", 26))}}, false},
		"作業用の領域":        {model.Input{Name: "p", WorkspaceMB: 2048, WorkspacePath: "/work", Steps: steps(1)}, true},
		"作業用の領域が上限":     {model.Input{Name: "p", WorkspaceMB: model.MaxWorkspaceMB, WorkspacePath: "/work", Steps: steps(1)}, true},
		"作業用の領域が大きすぎる":  {model.Input{Name: "p", WorkspaceMB: model.MaxWorkspaceMB + 1024, WorkspacePath: "/work", Steps: steps(1)}, false},
		"倍数でない大きさ":      {model.Input{Name: "p", WorkspaceMB: 1000, WorkspacePath: "/work", Steps: steps(1)}, false},
		"場所だけ":          {model.Input{Name: "p", WorkspacePath: "/work", Steps: steps(1)}, false},
		"相対の場所":         {model.Input{Name: "p", WorkspaceMB: 1024, WorkspacePath: "work", Steps: steps(1)}, false},
		"コマンドが空":        {model.Input{Name: "p", Steps: []model.Step{{Name: "a", SpecID: "spec"}}}, false},
		"spec が無い":      {model.Input{Name: "p", Steps: []model.Step{{Name: "a", Command: "x"}}}, false},
		"やり直しが多すぎる":     {model.Input{Name: "p", Steps: []model.Step{{Name: "a", SpecID: "spec", Command: "x", Retries: 11}}}, false},
		"全体の時間が長すぎる":    {model.Input{Name: "p", TimeoutSeconds: model.MaxTimeoutSeconds + 1, Steps: steps(1)}, false},
		"step の時間が負":    {model.Input{Name: "p", Steps: []model.Step{{Name: "a", SpecID: "spec", Command: "x", TimeoutSeconds: -1}}}, false},
		"大きさが範囲の外(CPU)": {model.Input{Name: "p", Steps: []model.Step{{Name: "a", SpecID: "spec", Command: "x", CPUMillis: 100000}}}, false},
	}
	for name, testCase := range cases {
		var pipeline model.Pipeline
		applyError := pipeline.Apply(testCase.input, time.Now())
		if (applyError == nil) != testCase.ok {
			test.Errorf("%s: %v", name, applyError)
		}
		if applyError != nil && !errors.Is(applyError, model.ErrInvalid) {
			test.Errorf("%s: 入力の誤りのはずです: %v", name, applyError)
		}
	}
}

// TestRun_中止と失敗で残りを閉じる は、終わっていない step の閉じ方と、runtime の名前を確かめる。
func TestRun_中止と失敗で残りを閉じる(test *testing.T) {
	run := model.Run{PipelineName: "report", Number: 3, Steps: []model.RunStep{{State: model.StepSucceeded}, {State: model.StepRunning}, {State: model.StepPending}}}
	cancelled := run.CancelledSteps(time.Now())
	if cancelled[0].State != model.StepSucceeded || cancelled[1].State != model.StepCancelled || cancelled[2].State != model.StepSkipped {
		test.Fatalf("中止の閉じ方が違います: %v", cancelled)
	}
	if failed := run.FailedSteps(time.Now()); failed[1].State != model.StepFailed || run.Steps[1].State != model.StepRunning {
		test.Fatalf("失敗の閉じ方が違います: %v", failed)
	}
	if run.RuntimeName() != "report-3" {
		test.Fatal(run.RuntimeName())
	}
}
