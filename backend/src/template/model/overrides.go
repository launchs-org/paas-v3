package model

import (
	"fmt"
	"strings"

	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// EnvOverride は、環境変数 1 つの上書きか追加。
type EnvOverride struct {
	// Name と Value は、名前と値。
	Name  string `json:"name"`
	Value string `json:"value"`
}

// FileOverride は、設定ファイル 1 つの上書きか追加。
type FileOverride struct {
	// Path は、コンテナの中の絶対パス。Content は、中身。
	Path    string `json:"path"`
	Content string `json:"content"`
}

// WorkloadOverride は、ワークロード 1 つの「詳しい設定」。省いた項目は、テンプレートのまま。
type WorkloadOverride struct {
	// CPU はコア(0.05〜4)、MemoryMB は MB(64〜8192)。省くと、テンプレートの値。
	CPU      *float64 `json:"cpu"`
	MemoryMB *int     `json:"memory_mb"`
	// Env は、足すか上書きする環境変数。Files は、足すか上書きする設定ファイル。
	Env   []EnvOverride  `json:"env"`
	Files []FileOverride `json:"files"`
}

// VolumeOverride は、ボリューム 1 つの「詳しい設定」。
type VolumeOverride struct {
	// SizeMB は、容量(MB。1024 の倍数)。
	SizeMB *int `json:"size_mb"`
}

// Overrides は、適用のときの「詳しい設定」(ワークロードごと、ボリュームごと)。キーは、テンプレートの中の名前。
type Overrides struct {
	// Workloads と Volumes は、テンプレートの中の名前 → 上書き。
	Workloads map[string]WorkloadOverride `json:"workloads"`
	Volumes   map[string]VolumeOverride   `json:"volumes"`
}

// Apply は、上書きを計画に当てる。prefix は、計画の名前に付けた前置き(上書きのキーは、前置きなしの名前)。
// 知らない名前、範囲の外の値は、エラーにする。
func (overrides Overrides) Apply(plan *Plan, prefix string) error {
	for name, change := range overrides.Workloads {
		index := plan.workloadIndex(prefix + name)
		if index < 0 {
			return fmt.Errorf("ワークロード %q は、このテンプレートにありません", name)
		}
		if changeError := change.apply(&plan.Workloads[index]); changeError != nil {
			return fmt.Errorf("ワークロード %s: %w", name, changeError)
		}
	}
	for name, change := range overrides.Volumes {
		found := false
		for index := range plan.Volumes {
			if plan.Volumes[index].Name != prefix+name {
				continue
			}
			found = true
			if change.SizeMB != nil {
				if *change.SizeMB < mbPerGiB || *change.SizeMB%mbPerGiB != 0 {
					return fmt.Errorf("ボリューム %s: 容量は 1024 の倍数にしてください", name)
				}
				plan.Volumes[index].SizeMB = *change.SizeMB
			}
		}
		if !found {
			return fmt.Errorf("ボリューム %q は、このテンプレートにありません", name)
		}
	}
	return nil
}

// workloadIndex は、計画の中のワークロードの位置を返す(無ければ -1)。
func (plan Plan) workloadIndex(name string) int {
	for index := range plan.Workloads {
		if plan.Workloads[index].Name == name {
			return index
		}
	}
	return -1
}

// apply は、ワークロード 1 つに上書きを当てる。
func (change WorkloadOverride) apply(workload *PlanWorkload) error {
	if change.CPU != nil {
		workload.CPUMillis = workloadmodel.CoresToMillis(*change.CPU)
	}
	if change.MemoryMB != nil {
		workload.MemoryMB = *change.MemoryMB
	}
	if change.CPU != nil || change.MemoryMB != nil {
		if sizeError := workloadmodel.ValidateSize(workload.CPUMillis, workload.MemoryMB); sizeError != nil {
			return sizeError
		}
	}
	for _, env := range change.Env {
		if env.Name == "" || strings.ContainsAny(env.Name, "= \n") {
			return fmt.Errorf("環境変数の名前 %q が正しくありません", env.Name)
		}
		workload.setEnv(env)
	}
	for _, file := range change.Files {
		if !strings.HasPrefix(file.Path, "/") {
			return fmt.Errorf("設定ファイルの場所 %q は / で始めてください", file.Path)
		}
		workload.setFile(file)
	}
	return nil
}

// setEnv は、環境変数を、同じ名前があれば上書きし、無ければ足す。
func (workload *PlanWorkload) setEnv(env EnvOverride) {
	for index := range workload.Env {
		if workload.Env[index].Name == env.Name {
			workload.Env[index].Value = env.Value
			return
		}
	}
	workload.Env = append(workload.Env, PlanEnv{Name: env.Name, Value: env.Value})
}

// setFile は、設定ファイルを、同じ場所があれば上書きし、無ければ足す。
func (workload *PlanWorkload) setFile(file FileOverride) {
	for index := range workload.Files {
		if workload.Files[index].Path == file.Path {
			workload.Files[index].Content = file.Content
			return
		}
	}
	workload.Files = append(workload.Files, PlanFile{Path: file.Path, Content: file.Content})
}

// Footprint は、計画が使う量(ワークロードの数、CPU、メモリ、ボリュームの数と容量)。上限の確認に使う。
func (plan Plan) Footprint() (workloads []Footprint, volumeSizes []int) {
	for _, workload := range plan.Workloads {
		workloads = append(workloads, Footprint{CPUMillis: workload.CPUMillis, MemoryMB: workload.MemoryMB, Count: workload.Count})
	}
	for _, volume := range plan.Volumes {
		volumeSizes = append(volumeSizes, volume.SizeMB)
	}
	return workloads, volumeSizes
}

// Footprint は、ワークロード 1 つが使う量(1 台分と台数)。
type Footprint struct {
	CPUMillis int
	MemoryMB  int
	Count     int
}
