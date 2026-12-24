package model_test

import (
	"errors"
	"testing"

	"github.com/launchs-org/paas-v3/src/quota/model"
)

// limitsForTest は、テスト用の上限。
func limitsForTest() model.Limits {
	return model.Limits{Projects: 2, Workloads: 3, Volumes: 2, VolumeTotalMB: 4096, VolumeMB: 3072, CPUMillis: 1000, MemoryMB: 1024}
}

// TestCheck は、上限の判断(ちょうどは通り、超えると断る)を確かめる。
func TestCheck(test *testing.T) {
	limits := limitsForTest()
	cases := []struct {
		name    string
		check   func() error
		wantErr bool
	}{
		{"プロジェクトの数が上限未満", func() error { return limits.CheckProject(model.Usage{Projects: 1}) }, false},
		{"プロジェクトの数が上限", func() error { return limits.CheckProject(model.Usage{Projects: 2}) }, true},
		{"ワークロードが CPU の上限ちょうど", func() error {
			return limits.CheckWorkload(model.Usage{}, model.Footprint{CPUMillis: 250, MemoryMB: 256, Count: 4})
		}, false},
		{"ワークロードが CPU の上限を超える", func() error {
			return limits.CheckWorkload(model.Usage{}, model.Footprint{CPUMillis: 500, MemoryMB: 256, Count: 3})
		}, true},
		{"台数を増やして超える", func() error {
			return limits.CheckShape(model.Usage{Workloads: 1, CPUMillis: 500, MemoryMB: 512}, model.Footprint{CPUMillis: 250, MemoryMB: 256, Count: 2}, model.Footprint{CPUMillis: 250, MemoryMB: 256, Count: 5})
		}, true},
		{"台数を減らす", func() error {
			return limits.CheckShape(model.Usage{Workloads: 1, CPUMillis: 1000, MemoryMB: 1024}, model.Footprint{CPUMillis: 250, MemoryMB: 256, Count: 4}, model.Footprint{CPUMillis: 250, MemoryMB: 256, Count: 1})
		}, false},
		{"ボリューム 1 つが大きすぎる", func() error { return limits.CheckVolume(model.Usage{}, 4096) }, true},
		{"ボリュームの合計を超える", func() error { return limits.CheckVolume(model.Usage{Volumes: 1, VolumeTotalMB: 2048}, 3072) }, true},
		{"拡大して合計を超える", func() error { return limits.CheckResize(model.Usage{Volumes: 2, VolumeTotalMB: 4096}, 1024, 2048) }, true},
		{"拡大して収まる", func() error { return limits.CheckResize(model.Usage{Volumes: 1, VolumeTotalMB: 1024}, 1024, 2048) }, false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			checkError := testCase.check()
			if (checkError != nil) != testCase.wantErr {
				test.Fatalf("結果が違います: %v", checkError)
			}
			var exceeded *model.ExceededError
			if checkError != nil && !errors.As(checkError, &exceeded) {
				test.Errorf("ExceededError ではありません: %v", checkError)
			}
		})
	}
}

// TestCheckBundle は、まとめて足すとき、1 つずつ足したものとして確かめることを確かめる。
func TestCheckBundle(test *testing.T) {
	limits := limitsForTest()
	two := []model.Footprint{{CPUMillis: 250, MemoryMB: 256, Count: 1}, {CPUMillis: 250, MemoryMB: 256, Count: 1}}
	if checkError := limits.CheckBundle(model.Usage{}, two, []int{1024, 1024}); checkError != nil {
		test.Fatalf("収まるものを断りました: %v", checkError)
	}
	if checkError := limits.CheckBundle(model.Usage{Workloads: 2}, two, nil); checkError == nil {
		test.Error("ワークロードの数の超過を断っていません")
	}
	if checkError := limits.CheckBundle(model.Usage{}, nil, []int{3072, 3072}); checkError == nil {
		test.Error("ボリュームの合計の超過を断っていません")
	}
}
