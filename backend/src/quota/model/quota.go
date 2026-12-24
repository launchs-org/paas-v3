// Package model は、利用者ごとの上限と使用量、上限を超えるかの判断を持つ。DB にも HTTP にも触れない。
package model

import "fmt"

// Limits は、利用者 1 人の上限。
type Limits struct {
	// Projects は、プロジェクトの数。
	Projects int `json:"projects"`
	// Workloads は、ワークロードの数。
	Workloads int `json:"workloads"`
	// Volumes は、ボリュームの数。
	Volumes int `json:"volumes"`
	// VolumeTotalMB は、ボリュームの容量の合計(MB)。
	VolumeTotalMB int `json:"volume_total_mb"`
	// VolumeMB は、ボリューム 1 つの容量(MB)。
	VolumeMB int `json:"volume_mb"`
	// CPUMillis は、CPU の合計(1000 = 1 コア)。台数をかけて数える。
	CPUMillis int `json:"cpu_millis"`
	// MemoryMB は、メモリの合計(MB)。台数をかけて数える。
	MemoryMB int `json:"memory_mb"`
}

// Usage は、利用者 1 人の使用量。
type Usage struct {
	// Projects 以下は、Limits と同じ項目の、今の量。
	Projects      int `json:"projects"`
	Workloads     int `json:"workloads"`
	Volumes       int `json:"volumes"`
	VolumeTotalMB int `json:"volume_total_mb"`
	CPUMillis     int `json:"cpu_millis"`
	MemoryMB      int `json:"memory_mb"`
}

// ExceededError は、上限を超えるときのエラー。どの項目が、いくつ中いくつかを、利用者に伝える。
type ExceededError struct {
	// Resource は、項目の名前(日本語)。
	Resource string
	// Limit と Used は、上限と今の量。Want は、足そうとした量。
	Limit int
	Used  int
	Want  int
	// Unit は、単位。
	Unit string
}

// Error は、利用者に見せる文。
func (exceeded *ExceededError) Error() string {
	return fmt.Sprintf("%sの上限を超えます(上限 %d%s、今 %d%s、追加 %d%s)", exceeded.Resource, exceeded.Limit, exceeded.Unit, exceeded.Used, exceeded.Unit, exceeded.Want, exceeded.Unit)
}

// check は、使用量に追加分を足したものが上限に収まるかを確かめる。
func check(resource string, limit int, used int, want int, unit string) error {
	if want > 0 && used+want > limit {
		return &ExceededError{Resource: resource, Limit: limit, Used: used, Want: want, Unit: unit}
	}
	return nil
}

// CheckProject は、プロジェクトを 1 つ足せるかを確かめる。
func (limits Limits) CheckProject(usage Usage) error {
	return check("プロジェクトの数", limits.Projects, usage.Projects, 1, "個")
}

// Footprint は、ワークロードが使う量(1 台分の CPU とメモリと、台数)。
type Footprint struct {
	// CPUMillis と MemoryMB は 1 台分、Count は台数。
	CPUMillis int
	MemoryMB  int
	Count     int
}

// CheckWorkload は、ワークロードを足せるか(数、CPU、メモリ)を確かめる。
func (limits Limits) CheckWorkload(usage Usage, footprint Footprint) error {
	if numberError := check("ワークロードの数", limits.Workloads, usage.Workloads, 1, "個"); numberError != nil {
		return numberError
	}
	return limits.CheckShape(usage, Footprint{}, footprint)
}

// CheckShape は、ワークロードの大きさか台数を before から after に変えて、CPU とメモリの合計が上限に収まるかを確かめる(増える分だけを見る)。
func (limits Limits) CheckShape(usage Usage, before Footprint, after Footprint) error {
	if cpuError := check("CPU の合計", limits.CPUMillis, usage.CPUMillis, after.CPUMillis*after.Count-before.CPUMillis*before.Count, "ミリコア"); cpuError != nil {
		return cpuError
	}
	return check("メモリの合計", limits.MemoryMB, usage.MemoryMB, after.MemoryMB*after.Count-before.MemoryMB*before.Count, "MB")
}

// CheckVolume は、ボリュームを足せるか(1 つの容量、数、合計)を確かめる。
func (limits Limits) CheckVolume(usage Usage, sizeMB int) error {
	if sizeMB > limits.VolumeMB {
		return &ExceededError{Resource: "ボリューム 1 つの容量", Limit: limits.VolumeMB, Want: sizeMB, Unit: "MB"}
	}
	if numberError := check("ボリュームの数", limits.Volumes, usage.Volumes, 1, "個"); numberError != nil {
		return numberError
	}
	return check("ボリュームの容量の合計", limits.VolumeTotalMB, usage.VolumeTotalMB, sizeMB, "MB")
}

// CheckResize は、ボリュームの容量を増やせるかを確かめる。
func (limits Limits) CheckResize(usage Usage, oldMB int, newMB int) error {
	if newMB > limits.VolumeMB {
		return &ExceededError{Resource: "ボリューム 1 つの容量", Limit: limits.VolumeMB, Want: newMB, Unit: "MB"}
	}
	return check("ボリュームの容量の合計", limits.VolumeTotalMB, usage.VolumeTotalMB, newMB-oldMB, "MB")
}

// CheckBundle は、いくつかのワークロードとボリュームを、まとめて足せるかを確かめる(テンプレートの適用の前に、何も作らずに断るため)。
// 1 つずつ足したものとして、順に確かめる。
func (limits Limits) CheckBundle(usage Usage, workloads []Footprint, volumeSizes []int) error {
	for _, footprint := range workloads {
		if checkError := limits.CheckWorkload(usage, footprint); checkError != nil {
			return checkError
		}
		usage.Workloads++
		usage.CPUMillis += footprint.CPUMillis * footprint.Count
		usage.MemoryMB += footprint.MemoryMB * footprint.Count
	}
	for _, size := range volumeSizes {
		if checkError := limits.CheckVolume(usage, size); checkError != nil {
			return checkError
		}
		usage.Volumes++
		usage.VolumeTotalMB += size
	}
	return nil
}
