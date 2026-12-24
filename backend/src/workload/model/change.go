package model

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// 変更の種類(画面が絵や並びを決めるのに使う)。
const (
	ChangeImage   = "image"
	ChangeCPU     = "cpu"
	ChangeMemory  = "memory"
	ChangeEnv     = "env"
	ChangeFiles   = "files"
	ChangePorts   = "ports"
	ChangeVolumes = "volumes"
)

// Change は、ある版が、1 つ前の版から何を変えたかの 1 件。文には、環境変数の値や設定ファイルの中身を入れない(名前と場所だけ)。
type Change struct {
	// Kind は、変更の種類。Text は、画面に出す文。
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Snapshot は、版を比べるために取り出した、版の中身(秘密の値は、比べるためだけに持ち、文には出さない)。
type Snapshot struct {
	// Image は、イメージ。CPUMillis と MemoryMB は、大きさ。
	Image     string
	CPUMillis int
	MemoryMB  int
	// Env と Files は、名前(場所)から値(中身)への対応。値が分からないとき(控えが無いとき)は、値を空にして ValuesKnown を false にする。
	Env         map[string]string
	Files       map[string]string
	ValuesKnown bool
	// Ports と Mounts は、「名前 番号/種類」と「ボリューム → パス」の文。
	Ports  []string
	Mounts []string
}

// DescribeChanges は、前の版から後の版への変更を、決まった順(イメージ、CPU、メモリ、環境変数、設定ファイル、ポート、ボリューム)に返す。
func DescribeChanges(before Snapshot, after Snapshot) []Change {
	changes := []Change{}
	if before.Image != after.Image {
		changes = append(changes, Change{Kind: ChangeImage, Text: "イメージ: " + before.Image + " → " + after.Image})
	}
	if before.CPUMillis != after.CPUMillis {
		changes = append(changes, Change{Kind: ChangeCPU, Text: fmt.Sprintf("CPU: %g → %g コア", MillisToCores(before.CPUMillis), MillisToCores(after.CPUMillis))})
	}
	if before.MemoryMB != after.MemoryMB {
		changes = append(changes, Change{Kind: ChangeMemory, Text: fmt.Sprintf("メモリ: %d → %d MB", before.MemoryMB, after.MemoryMB)})
	}
	valuesKnown := before.ValuesKnown && after.ValuesKnown
	changes = append(changes, mapChanges(ChangeEnv, "環境変数", before.Env, after.Env, valuesKnown)...)
	changes = append(changes, mapChanges(ChangeFiles, "設定ファイル", before.Files, after.Files, valuesKnown)...)
	changes = append(changes, listChanges(ChangePorts, "ポート", before.Ports, after.Ports)...)
	changes = append(changes, listChanges(ChangeVolumes, "ボリューム", before.Mounts, after.Mounts)...)
	return changes
}

// mapChanges は、名前から値への対応の、足した、外した、値を書きかえた、を文にする。文に値は入れない。
func mapChanges(kind string, label string, before map[string]string, after map[string]string, valuesKnown bool) []Change {
	var added, removed, rewritten []string
	for name, value := range after {
		previous, existed := before[name]
		switch {
		case !existed:
			added = append(added, name)
		case valuesKnown && previous != value:
			rewritten = append(rewritten, name)
		}
	}
	for name := range before {
		if _, stays := after[name]; !stays {
			removed = append(removed, name)
		}
	}
	changes := []Change{}
	for _, group := range []struct {
		verb  string
		names []string
	}{{"を足した", added}, {"を外した", removed}, {"の値を書きかえた", rewritten}} {
		if len(group.names) > 0 {
			sort.Strings(group.names)
			changes = append(changes, Change{Kind: kind, Text: label + group.verb + ": " + strings.Join(group.names, "、")})
		}
	}
	return changes
}

// listChanges は、並びの、足した、外した、を文にする。
func listChanges(kind string, label string, before []string, after []string) []Change {
	var added, removed []string
	for _, item := range after {
		if !slices.Contains(before, item) {
			added = append(added, item)
		}
	}
	for _, item := range before {
		if !slices.Contains(after, item) {
			removed = append(removed, item)
		}
	}
	changes := []Change{}
	if len(added) > 0 {
		changes = append(changes, Change{Kind: kind, Text: label + "を足した: " + strings.Join(added, "、")})
	}
	if len(removed) > 0 {
		changes = append(changes, Change{Kind: kind, Text: label + "を外した: " + strings.Join(removed, "、")})
	}
	return changes
}
