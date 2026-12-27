package model

import (
	"reflect"
	"slices"

	"github.com/launchs-org/paas-v3/src/runtime"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// Merge は、動いているワークロードを新しい版にした Spec を返す。
// base は今まで適用していた版、current は今動いている設定、next は適用する版。
// current と base の差が、ワークロードごとの上書きなので残し、差の無い項目だけを next に合わせる。イメージはいつも next。
func Merge(base runtime.SpecInput, current runtime.SpecInput, next runtime.SpecInput) runtime.SpecInput {
	// 作るときに補うヘルスチェックを、比べる側にも補う(補っただけのものを、上書きと数えないように)。
	workloadmodel.DefaultReadiness(&base)
	result := next
	workloadmodel.DefaultReadiness(&result)
	result.Resources = current.Resources
	result.Command = pick(base.Command, current.Command, next.Command)
	result.Args = pick(base.Args, current.Args, next.Args)
	if !reflect.DeepEqual(base.HealthCheck, current.HealthCheck) {
		result.HealthCheck = current.HealthCheck
	}
	result.Env = mergeList(base.Env, current.Env, next.Env, func(env runtime.EnvVarInput) string { return env.Name }, func(left runtime.EnvVarInput, right runtime.EnvVarInput) bool { return left.Value == right.Value })
	result.Files = mergeList(base.Files, current.Files, next.Files, func(file runtime.FileInput) string { return file.Path }, func(left runtime.FileInput, right runtime.FileInput) bool { return left.Content == right.Content })
	result.Ports = mergeList(base.Ports, current.Ports, next.Ports, func(port runtime.Port) string { return port.Name }, func(left runtime.Port, right runtime.Port) bool { return left == right })
	result.Mounts = mergeMounts(base.Mounts, current.Mounts, next.Mounts)
	workloadmodel.PruneHealthCheck(&result)
	return result
}

// pick は、上書きしていれば current、していなければ next を返す。
func pick(base []string, current []string, next []string) []string {
	if slices.Equal(base, current) {
		return next
	}
	return current
}

// mergeList は、名前(key)ごとに、上書きを残して次の版に合わせる。
// ワークロードで足したものと変えたものは残し、ワークロードで消したものは消したままにする。版から消えたものは消す。
func mergeList[Item any](base []Item, current []Item, next []Item, key func(Item) string, same func(Item, Item) bool) []Item {
	find := func(list []Item, name string) (Item, bool) {
		index := slices.IndexFunc(list, func(item Item) bool { return key(item) == name })
		if index < 0 {
			var none Item
			return none, false
		}
		return list[index], true
	}
	var result []Item
	for _, wanted := range next {
		before, inBase := find(base, key(wanted))
		now, inCurrent := find(current, key(wanted))
		switch {
		case inCurrent && (!inBase || !same(before, now)):
			result = append(result, now)
		case !inCurrent && inBase:
			// ワークロードで消した。
		default:
			result = append(result, wanted)
		}
	}
	for _, now := range current {
		if _, inNext := find(next, key(now)); inNext {
			continue
		}
		if before, inBase := find(base, key(now)); !inBase || !same(before, now) {
			result = append(result, now)
		}
	}
	return result
}

// mergeMounts は、つないでいるボリュームを残す。版からつなぐ場所が消えたものだけを外す。
// 版に増えた場所は、つなぐボリュームが決まっていないので、つながない。
func mergeMounts(base []runtime.Mount, current []runtime.Mount, next []runtime.Mount) []runtime.Mount {
	has := func(list []runtime.Mount, path string) bool {
		return slices.ContainsFunc(list, func(mount runtime.Mount) bool { return mount.Path == path })
	}
	var result []runtime.Mount
	for _, mount := range current {
		if has(base, mount.Path) && !has(next, mount.Path) {
			continue
		}
		result = append(result, mount)
	}
	return result
}

// Overrides は、ワークロードが版から上書きしている項目の名前。
type Overrides struct {
	// Env と Files と Ports は、足したか変えた環境変数の名前、設定ファイルの場所、ポートの名前。
	Env   []string `json:"env"`
	Files []string `json:"files"`
	Ports []string `json:"ports"`
	// Command は、コマンドか引数を変えたか。HealthCheck は、ヘルスチェックを変えたか。
	Command     bool `json:"command"`
	HealthCheck bool `json:"health_check"`
}

// Diff は、base の版を動かしている current の上書きを返す。
func Diff(base runtime.SpecInput, current runtime.SpecInput) Overrides {
	workloadmodel.DefaultReadiness(&base)
	overrides := Overrides{Env: []string{}, Files: []string{}, Ports: []string{},
		Command:     !slices.Equal(base.Command, current.Command) || !slices.Equal(base.Args, current.Args),
		HealthCheck: !reflect.DeepEqual(base.HealthCheck, current.HealthCheck)}
	for _, env := range current.Env {
		if !slices.ContainsFunc(base.Env, func(other runtime.EnvVarInput) bool { return other.Name == env.Name && other.Value == env.Value }) {
			overrides.Env = append(overrides.Env, env.Name)
		}
	}
	for _, file := range current.Files {
		if !slices.ContainsFunc(base.Files, func(other runtime.FileInput) bool { return other.Path == file.Path && other.Content == file.Content }) {
			overrides.Files = append(overrides.Files, file.Path)
		}
	}
	for _, port := range current.Ports {
		if !slices.Contains(base.Ports, port) {
			overrides.Ports = append(overrides.Ports, port.Name)
		}
	}
	return overrides
}
