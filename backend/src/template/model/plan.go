package model

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// 1 つの volume の大きさは、runtime の GiB 単位に合わせて、1024 MB の倍数に切り上げる(512 → 1024)。
const mbPerGiB = 1024

// PlanVolume は、作るボリューム 1 つ。
type PlanVolume struct {
	// Name は、名前。SizeMB は、容量(1024 の倍数)。
	Name   string
	SizeMB int
}

// PlanPort は、ワークロードのポート 1 つ。
type PlanPort struct {
	// Name は、ポートの名前。Port は、番号。Protocol は、http、tcp、udp。
	Name     string
	Port     int
	Protocol string
}

// PlanMount は、ボリュームのつなぎ先。
type PlanMount struct {
	// Volume は、ボリュームの名前。Path は、つなぎ先。
	Volume string
	Path   string
}

// PlanEnv は、環境変数 1 つ。パスワードの変数を含むものは Secret にする。
type PlanEnv struct {
	// Name と Value は、名前と値。Secret は、応答に値を出さない印。
	Name   string
	Value  string
	Secret bool
}

// PlanFile は、置くファイル 1 つ。
type PlanFile struct {
	// Path は、パス。Content は、中身。Secret は、応答に中身を出さない印。
	Path    string
	Content string
	Secret  bool
}

// PlanWorkload は、作るワークロード 1 つ(展開が済んだもの)。
type PlanWorkload struct {
	// Name は、名前。Image は、イメージ。
	Name  string
	Image string
	// CPUMillis と MemoryMB は、大きさ。Count は、台数。
	CPUMillis int
	MemoryMB  int
	Count     int
	// Command と Args は、起動のコマンドと引数。
	Command []string
	Args    []string
	// Env と Files は、環境変数とファイル。Ports と Mounts は、ポートとボリュームのつなぎ先。
	Env    []PlanEnv
	Files  []PlanFile
	Ports  []PlanPort
	Mounts []PlanMount
}

// PlanRoute は、公開する path 1 件。
type PlanRoute struct {
	// Path は、パス。Workload は、届け先のワークロード。Port は、届け先のポートの名前。
	Path     string
	Workload string
	Port     string
}

// Plan は、テンプレートを展開した結果。作るものを、作る順(ボリューム → ワークロード → ルート)に持つ。
type Plan struct {
	// Volumes、Workloads、Routes は、作るもの。
	Volumes   []PlanVolume
	Workloads []PlanWorkload
	Routes    []PlanRoute
}

// expandScope は、展開に使う値(変数の値、プロジェクトの名前、ワークロードとボリュームの名前の前に付ける文字)。
type expandScope struct {
	values      map[string]string
	projectName string
	prefix      string
}

// expandText は、文字列の ${...} を 1 回の走査で置き換える(置き換えた値の中の ${...} は展開しない)。
// secret は、パスワードの変数の値が入ったかを返す。
func expandText(text string, template Template, scope expandScope) (string, bool, error) {
	values, projectName, prefix := scope.values, scope.projectName, scope.prefix
	passwords := map[string]bool{}
	for _, variable := range template.Variables {
		passwords[variable.Name] = variable.Type == VariablePassword
	}
	var builder strings.Builder
	secret := false
	rest := text
	for {
		start := strings.Index(rest, "${")
		if start < 0 {
			builder.WriteString(rest)
			return builder.String(), secret, nil
		}
		end := strings.Index(rest[start:], "}")
		if end < 0 {
			return "", false, fmt.Errorf("${ が閉じていません")
		}
		reference := rest[start+2 : start+end]
		value, found := lookup(reference, values, projectName, prefix)
		if !found {
			return "", false, fmt.Errorf("${%s} の値がありません", reference)
		}
		secret = secret || passwords[reference]
		builder.WriteString(rest[:start])
		builder.WriteString(value)
		rest = rest[start+end+1:]
	}
}

// lookup は、参照の値を引く。service.<名前>.dns は、同じプロジェクトの中から届く名前(ワークロードの名前)になる。
func lookup(reference string, values map[string]string, projectName string, prefix string) (string, bool) {
	switch {
	case reference == "project.name":
		return projectName, projectName != ""
	case strings.HasPrefix(reference, "service.") && strings.HasSuffix(reference, ".dns"):
		return prefix + strings.TrimSuffix(strings.TrimPrefix(reference, "service."), ".dns"), true
	default:
		value, found := values[reference]
		return value, found
	}
}

// Expand は、テンプレートを、変数の値で展開して、runtime の形(ワークロード、ボリューム、サービスのポート、ルート)の計画にする。
func (template Template) Expand(values map[string]string, projectName string, prefix string) (Plan, error) {
	scope := expandScope{values: values, projectName: projectName, prefix: prefix}
	var plan Plan
	for _, volume := range template.Volumes {
		sizeText, _, textError := expandText(volume.SizeMB, template, scope)
		if textError != nil {
			return Plan{}, fmt.Errorf("ボリューム %s: %w", volume.Name, textError)
		}
		size, parseError := strconv.Atoi(sizeText)
		if parseError != nil || size < 1 {
			return Plan{}, fmt.Errorf("ボリューム %s: 容量は 1 以上の整数にしてください(%q)", volume.Name, sizeText)
		}
		plan.Volumes = append(plan.Volumes, PlanVolume{Name: prefix + volume.Name, SizeMB: (size + mbPerGiB - 1) / mbPerGiB * mbPerGiB})
	}
	httpPorts := template.httpPortNumbers()
	for _, deploy := range template.Deploys {
		workload, workloadError := template.expandDeploy(deploy, scope, httpPorts)
		if workloadError != nil {
			return Plan{}, fmt.Errorf("ワークロード %s: %w", deploy.Name, workloadError)
		}
		plan.Workloads = append(plan.Workloads, workload)
	}
	for _, rule := range template.Rules {
		plan.Routes = append(plan.Routes, PlanRoute{Path: rule.Path, Workload: prefix + rule.Deploy, Port: template.portName(rule.Deploy, rule.Port)})
	}
	return plan, nil
}

// httpPortNumbers は、公開(ルート)の届け先になるポート(ワークロードの名前 → 番号の集合)を返す。
// runtime は、ルートに出せるポートを http に限るので、これらのポートだけ http にし、他は tcp にする。
func (template Template) httpPortNumbers() map[string]map[int]bool {
	result := map[string]map[int]bool{}
	for _, rule := range template.Rules {
		if result[rule.Deploy] == nil {
			result[rule.Deploy] = map[int]bool{}
		}
		result[rule.Deploy][rule.Port] = true
	}
	return result
}

// portName は、ワークロードのポートの番号から、ポートの名前を返す。
func (template Template) portName(deploy string, port int) string {
	for _, service := range template.Services {
		if service.Deploy != deploy {
			continue
		}
		for _, candidate := range service.Ports {
			if candidate.Port == port {
				return candidate.Name
			}
		}
	}
	return ""
}

// expandDeploy は、ワークロード 1 つを展開する。
func (template Template) expandDeploy(deploy Deploy, scope expandScope, httpPorts map[string]map[int]bool) (PlanWorkload, error) {
	cpuMillis, memoryMB, _ := specSize(deploy.Spec)
	count := 1
	if deploy.Replicas != nil {
		count = *deploy.Replicas
	}
	workload := PlanWorkload{Name: scope.prefix + deploy.Name, CPUMillis: cpuMillis, MemoryMB: memoryMB, Count: count}
	expand := func(text string) (string, bool, error) { return expandText(text, template, scope) }
	var expandError error
	if workload.Image, _, expandError = expand(deploy.Image); expandError != nil {
		return PlanWorkload{}, expandError
	}
	if deploy.Command != "" {
		command, _, commandError := expand(deploy.Command)
		if commandError != nil {
			return PlanWorkload{}, commandError
		}
		workload.Command = []string{command}
	}
	for _, argument := range deploy.Args {
		expanded, _, argumentError := expand(argument)
		if argumentError != nil {
			return PlanWorkload{}, argumentError
		}
		workload.Args = append(workload.Args, expanded)
	}
	if envError := template.expandEnv(deploy, expand, &workload); envError != nil {
		return PlanWorkload{}, envError
	}
	if fileError := template.expandFiles(deploy, expand, &workload); fileError != nil {
		return PlanWorkload{}, fileError
	}
	for _, mount := range deploy.Mounts {
		workload.Mounts = append(workload.Mounts, PlanMount{Volume: scope.prefix + mount.Volume, Path: mount.Path})
	}
	for _, service := range template.Services {
		if service.Deploy != deploy.Name {
			continue
		}
		for _, port := range service.Ports {
			protocol := port.Protocol
			if httpPorts[deploy.Name][port.Port] {
				protocol = "http"
			}
			workload.Ports = append(workload.Ports, PlanPort{Name: port.Name, Port: port.Port, Protocol: protocol})
		}
	}
	return workload, nil
}

// expandEnv は、環境変数を展開する。パスワードの変数を含むものは Secret にする。順番を決めるため、名前の昇順にする。
func (template Template) expandEnv(deploy Deploy, expand func(string) (string, bool, error), workload *PlanWorkload) error {
	names := make([]string, 0, len(deploy.Env))
	for name := range deploy.Env {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		value, secret, expandError := expand(deploy.Env[name])
		if expandError != nil {
			return fmt.Errorf("env %s: %w", name, expandError)
		}
		workload.Env = append(workload.Env, PlanEnv{Name: name, Value: value, Secret: secret})
	}
	return nil
}

// expandFiles は、ファイルと、共有の設定ファイルのつなぎ先を、ワークロードのファイルとして展開する。
func (template Template) expandFiles(deploy Deploy, expand func(string) (string, bool, error), workload *PlanWorkload) error {
	for _, file := range deploy.Files {
		content, secret, expandError := expand(file.Content)
		if expandError != nil {
			return fmt.Errorf("files %s: %w", file.Path, expandError)
		}
		workload.Files = append(workload.Files, PlanFile{Path: file.Path, Content: content, Secret: secret})
	}
	for _, mount := range deploy.ConfigMaps {
		source, _ := template.configMapFile(mount.ConfigMap, mount.Key)
		content, secret, expandError := expand(source.Content)
		if expandError != nil {
			return fmt.Errorf("configmap %s/%s: %w", mount.ConfigMap, mount.Key, expandError)
		}
		workload.Files = append(workload.Files, PlanFile{Path: mount.Path, Content: content, Secret: secret})
	}
	return nil
}

// ExpandNotes は、作ったあとの案内の ${変数} を、入力した値(自動で作ったパスワードを含む)で置き換える。
func (template Template) ExpandNotes(values map[string]string, projectName string) string {
	notes, _, expandError := expandText(template.Notes, template, expandScope{values: values, projectName: projectName})
	if expandError != nil {
		return template.Notes
	}
	return notes
}
