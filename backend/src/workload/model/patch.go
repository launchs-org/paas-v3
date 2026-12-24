package model

import (
	"strings"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// EnvPatch は、環境変数 1 つの入力。Value が nil で、同じ名前の秘密の値がすでにあれば、今の値を残す
// (画面は秘密の値を知らないので、変えない項目を送り直さなくてよいようにするため)。
type EnvPatch struct {
	// Name は、名前。
	Name string `json:"name"`
	// Value は、値(nil なら、今の値を残す)。
	Value *string `json:"value"`
	// Secret は、秘密にするか(応答にも値を出さない)。
	Secret bool `json:"secret"`
}

// FilePatch は、設定ファイル 1 つの入力。Content が nil なら、今の中身を残す。
type FilePatch struct {
	// Path は、コンテナの中のパス。
	Path string `json:"path"`
	// Content は、中身(nil なら、今の中身を残す)。
	Content *string `json:"content"`
	// Secret は、秘密にするか。
	Secret bool `json:"secret"`
}

// Patch は、Spec の変更。送った項目だけを変える(nil の項目は変えない)。
type Patch struct {
	// Image は、イメージ。
	Image *string `json:"image"`
	// CPU は、コア(0.05 〜 4)。
	CPU *float64 `json:"cpu"`
	// MemoryMB は、メモリ(MB)。
	MemoryMB *int `json:"memory_mb"`
	// Command と Args は、起動のコマンドと引数(空の配列で消す)。
	Command *[]string `json:"command"`
	Args    *[]string `json:"args"`
	// Env と Files は、全体の置き換え。
	Env   *[]EnvPatch  `json:"env"`
	Files *[]FilePatch `json:"files"`
	// Ports は、ポート全体の置き換え。
	Ports *[]runtime.Port `json:"ports"`
	// HealthCheck は、ヘルスチェックの置き換え(空のオブジェクトで消す)。
	HealthCheck *runtime.HealthCheck `json:"health_check"`
}

// Apply は、変更を Spec に当てる。範囲の誤りは ErrXxx で返す。
func (patch Patch) Apply(spec *runtime.SpecInput) error {
	if patch.Image != nil {
		image := strings.TrimSpace(*patch.Image)
		if image == "" {
			return ErrImage
		}
		spec.Image = image
	}
	if spec.Resources == nil {
		spec.Resources = &runtime.Resources{CPUMillis: DefaultCPUMillis, MemoryMiB: DefaultMemoryMB}
	}
	if patch.CPU != nil {
		spec.Resources.CPUMillis = CoresToMillis(*patch.CPU)
	}
	if patch.MemoryMB != nil {
		spec.Resources.MemoryMiB = *patch.MemoryMB
	}
	if patch.Command != nil {
		spec.Command = *patch.Command
	}
	if patch.Args != nil {
		spec.Args = *patch.Args
	}
	if patch.Env != nil {
		spec.Env = mergeEnv(spec.Env, *patch.Env)
	}
	if patch.Files != nil {
		spec.Files = mergeFiles(spec.Files, *patch.Files)
	}
	if patch.Ports != nil {
		spec.Ports = *patch.Ports
	}
	if patch.HealthCheck != nil {
		spec.HealthCheck = patch.HealthCheck
		if spec.HealthCheck.Readiness == nil && spec.HealthCheck.Liveness == nil {
			spec.HealthCheck = nil
		}
	}
	_, shapeError := NewShape(spec.Resources.CPUMillis, spec.Resources.MemoryMiB, 0)
	return shapeError
}

// mergeEnv は、環境変数を置き換える。値を省いた項目は、同じ名前の今の値を残す。
func mergeEnv(current []runtime.EnvVarInput, patches []EnvPatch) []runtime.EnvVarInput {
	existing := map[string]runtime.EnvVarInput{}
	for _, item := range current {
		existing[item.Name] = item
	}
	merged := make([]runtime.EnvVarInput, 0, len(patches))
	for _, patch := range patches {
		item := runtime.EnvVarInput{Name: patch.Name, Secret: patch.Secret}
		if patch.Value != nil {
			item.Value = *patch.Value
		} else if previous, found := existing[patch.Name]; found {
			item.Value = previous.Value
		}
		merged = append(merged, item)
	}
	return merged
}

// mergeFiles は、設定ファイルを置き換える。中身を省いた項目は、同じパスの今の中身を残す。
func mergeFiles(current []runtime.FileInput, patches []FilePatch) []runtime.FileInput {
	existing := map[string]runtime.FileInput{}
	for _, item := range current {
		existing[item.Path] = item
	}
	merged := make([]runtime.FileInput, 0, len(patches))
	for _, patch := range patches {
		item := runtime.FileInput{Path: patch.Path, Secret: patch.Secret}
		if patch.Content != nil {
			item.Content = *patch.Content
		} else if previous, found := existing[patch.Path]; found {
			item.Content = previous.Content
		}
		merged = append(merged, item)
	}
	return merged
}
