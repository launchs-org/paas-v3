// Package model は、パイプライン(定義)と実行の規則を持つ。DB にも HTTP にも触れない。
package model

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	jobmodel "github.com/launchs-org/paas-v3/src/job/model"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// 定義の上限と既定。
const (
	// MaxSteps は、step の数の上限(runtime の制限)。
	MaxSteps = 20
	// MaxPipelinesPerProject は、プロジェクトに作れるパイプラインの数。
	MaxPipelinesPerProject = 50
	// DefaultTimeoutSeconds は、全体と step の制限時間の既定。MaxTimeoutSeconds は上限(runtime の既定の上限と同じ 24 時間)。
	DefaultTimeoutSeconds = 3600
	MaxTimeoutSeconds     = 86400
	// MaxRetries は、step のやり直しの回数の上限(runtime の既定の上限)。
	MaxRetries = 10
	// maxWorkloadName は、runtime の名前の長さの上限。step の Workload は「名前-回の番号-step の名前」になる。
	maxWorkloadName = 63
	// numberReserve は、回の番号のために残す長さ(「-」と 6 桁)。定義を作る時点で確かめて、何回実行しても作れなくならないようにする。
	numberReserve = 7
	// MaxNameAndStep は、パイプラインの名前と step の名前を合わせた長さの上限(間の「-」と番号を除く)。
	MaxNameAndStep = maxWorkloadName - 1 - numberReserve
	// gibibyteMB は、作業用の領域の大きさの単位(runtime は GiB 単位)。
	gibibyteMB = 1024
	// MaxWorkspaceMB は、作業用の領域の大きさの上限(runtime の Volume の大きさの上限の既定 1000 GiB と同じ)。
	MaxWorkspaceMB = 1000 * gibibyteMB
	// maxPathLength は、作業用の領域の場所の長さの上限。
	maxPathLength = 255
)

// namePattern は、runtime の名前の形(英小文字で始まり、英小文字、数字、-。末尾は - でない)。
var namePattern = regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)

// ErrInvalid は、定義の入力が正しくないとき(errors.Is で見分ける。文は利用者に見せてよい)。
var ErrInvalid = errors.New("パイプラインの定義が正しくありません")

// invalid は、利用者に見せる文を持つ入力の誤りを作る。
func invalid(format string, arguments ...any) error {
	return &InvalidError{Message: fmt.Sprintf(format, arguments...)}
}

// InvalidError は、入力の誤り。
type InvalidError struct {
	// Message は、利用者に見せる文。
	Message string
}

// Error は、error インターフェースの実装。
func (invalidError *InvalidError) Error() string { return invalidError.Message }

// Is は、ErrInvalid と同じ種類だと答える。
func (invalidError *InvalidError) Is(target error) bool { return target == ErrInvalid }

// Step は、定義の step 1 つ。
type Step struct {
	// Name は、step の名前。
	Name string
	// SpecID と SpecName は、起動する spec(SpecName は表示用で、読み出しのときに入る)。
	SpecID   string
	SpecName string
	// Command は、利用者が書いたコマンド。
	Command string
	// CPUMillis と MemoryMB は、大きさ。
	CPUMillis int
	MemoryMB  int
	// Retries は、失敗したときにやり直す回数。TimeoutSeconds は、step の制限時間。
	Retries        int
	TimeoutSeconds int
	// Volumes は、spec のデータの場所ごとに使う、共有のボリュームの名前。
	Volumes map[string]string
}

// 定義の種類。
const (
	// KindUser は、利用者が作った定義。
	KindUser = "user"
	// KindBuild は、組み込みのビルド(読み取り専用。step は保存せず、実行のたびに組み立てる)。
	KindBuild = "build"
)

// Builtin は、組み込みの定義(変更も削除もできない)か。
func (pipeline Pipeline) Builtin() bool { return pipeline.Kind == KindBuild }

// Pipeline は、パイプラインの定義。
type Pipeline struct {
	// ID と ProjectID と UserID は、ID と持ち主。
	ID        string
	ProjectID string
	UserID    string
	// Name は、名前(runtime の名前の元)。
	Name string
	// Kind は、利用者の定義か、組み込み(ビルド)か。空は利用者の定義。
	Kind string
	// TimeoutSeconds は、全体の制限時間。
	TimeoutSeconds int
	// WorkspaceMB と WorkspacePath は、作業用の領域(使わなければ 0 と空)。
	WorkspaceMB   int
	WorkspacePath string
	// Steps は、実行の順の step。
	Steps []Step
	// CreatedAt と UpdatedAt は、作った時刻と変えた時刻。
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Input は、定義を作る、変えるときの入力。0 の項目は、既定にする。
type Input struct {
	// Name と TimeoutSeconds と WorkspaceMB と WorkspacePath と Steps は、そのままの入力。
	Name           string
	TimeoutSeconds int
	WorkspaceMB    int
	WorkspacePath  string
	Steps          []Step
}

// Apply は、入力を検証して、定義の内容を置き換える。spec があるかは、service が確かめる。
func (pipeline *Pipeline) Apply(input Input, now time.Time) error {
	name := strings.TrimSpace(input.Name)
	if !namePattern.MatchString(name) {
		return invalid("パイプラインの名前は、英小文字で始め、英小文字、数字、- だけにしてください(末尾に - は使えません)")
	}
	timeout := input.TimeoutSeconds
	if timeout == 0 {
		timeout = DefaultTimeoutSeconds
	}
	if timeout < 1 || timeout > MaxTimeoutSeconds {
		return invalid("全体の制限時間は、1 秒〜24 時間にしてください")
	}
	if workspaceError := checkWorkspace(input.WorkspaceMB, input.WorkspacePath); workspaceError != nil {
		return workspaceError
	}
	steps, stepsError := newSteps(name, input.Steps)
	if stepsError != nil {
		return stepsError
	}
	pipeline.Name, pipeline.TimeoutSeconds, pipeline.WorkspaceMB, pipeline.WorkspacePath, pipeline.Steps = name, timeout, input.WorkspaceMB, input.WorkspacePath, steps
	pipeline.UpdatedAt = now
	return nil
}

// checkWorkspace は、作業用の領域の指定を確かめる(大きさと場所は、両方あるか、両方無いか)。
func checkWorkspace(sizeMB int, location string) error {
	if sizeMB == 0 && location == "" {
		return nil
	}
	if sizeMB < gibibyteMB || sizeMB%gibibyteMB != 0 {
		return invalid("作業用の領域の大きさは、1024 MB の倍数にしてください")
	}
	if sizeMB > MaxWorkspaceMB {
		return invalid("作業用の領域の大きさは、%d MB 以下にしてください", MaxWorkspaceMB)
	}
	if len(location) > maxPathLength || !strings.HasPrefix(location, "/") || location == "/" || path.Clean(location) != location {
		return invalid("作業用の領域の場所は、/workspace のような絶対パスにしてください")
	}
	return nil
}

// newSteps は、step の並びを検証して、既定値を補った写しを返す。
func newSteps(pipelineName string, inputs []Step) ([]Step, error) {
	if len(inputs) < 1 || len(inputs) > MaxSteps {
		return nil, invalid("step は、1〜%d 個にしてください", MaxSteps)
	}
	steps := make([]Step, 0, len(inputs))
	seen := map[string]bool{}
	for index, input := range inputs {
		step, stepError := newStep(pipelineName, index+1, input)
		if stepError != nil {
			return nil, stepError
		}
		if seen[step.Name] {
			return nil, invalid("step の名前「%s」が重なっています", step.Name)
		}
		seen[step.Name] = true
		steps = append(steps, step)
	}
	return steps, nil
}

// newStep は、step 1 つを検証して、既定値を補う。number は、利用者に見せる順番。
func newStep(pipelineName string, number int, step Step) (Step, error) {
	step.Name = strings.TrimSpace(step.Name)
	step.Command = strings.TrimSpace(step.Command)
	if !namePattern.MatchString(step.Name) {
		return Step{}, invalid("step %d の名前は、英小文字で始め、英小文字、数字、- だけにしてください(末尾に - は使えません)", number)
	}
	if len(pipelineName)+len(step.Name) > MaxNameAndStep {
		return Step{}, invalid("パイプラインの名前と step「%s」の名前は、合わせて %d 文字までにしてください", step.Name, MaxNameAndStep)
	}
	if step.SpecID == "" {
		return Step{}, invalid("step「%s」の spec を選んでください", step.Name)
	}
	if _, splitError := jobmodel.SplitCommand(step.Command); splitError != nil {
		return Step{}, invalid("step「%s」: %s", step.Name, splitError.Error())
	}
	return step.withSize()
}

// withSize は、大きさ、制限時間、やり直しの回数を、既定値を補って確かめる。
func (step Step) withSize() (Step, error) {
	if step.CPUMillis == 0 {
		step.CPUMillis = workloadmodel.DefaultCPUMillis
	}
	if step.MemoryMB == 0 {
		step.MemoryMB = workloadmodel.DefaultMemoryMB
	}
	if _, shapeError := workloadmodel.NewShape(step.CPUMillis, step.MemoryMB, 1); shapeError != nil {
		return Step{}, invalid("step「%s」: %s", step.Name, shapeError.Error())
	}
	if step.TimeoutSeconds == 0 {
		step.TimeoutSeconds = DefaultTimeoutSeconds
	}
	if step.TimeoutSeconds < 1 || step.TimeoutSeconds > MaxTimeoutSeconds {
		return Step{}, invalid("step「%s」の制限時間は、1 秒〜24 時間にしてください", step.Name)
	}
	if step.Retries < 0 || step.Retries > MaxRetries {
		return Step{}, invalid("step「%s」のやり直しは、0〜%d 回にしてください", step.Name, MaxRetries)
	}
	return step, nil
}

// Peak は、実行の間に確保する CPU とメモリ(step は 1 つずつ動くので、それぞれの最大)。
func (pipeline Pipeline) Peak() (cpuMillis int, memoryMB int) {
	for _, step := range pipeline.Steps {
		cpuMillis, memoryMB = max(cpuMillis, step.CPUMillis), max(memoryMB, step.MemoryMB)
	}
	return cpuMillis, memoryMB
}
