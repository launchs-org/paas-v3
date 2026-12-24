package model

import "strconv"

// Describe は、適用の記録から、テンプレートの名前と、そのワークロードがデータベースかを返す(テンプレートが無ければ found が false)。
// applyName は適用のときの公開名。同じテンプレートを 2 回入れると、2 回目のワークロードの名前は「<公開名>-<定義の名前>」になるので、どちらの名前でも定義と照らす。
func (registry *Registry) Describe(templateID string, applyName string, workloadName string) (string, bool, bool) {
	template, found := registry.Get(templateID)
	if !found {
		return "", false, false
	}
	for _, deploy := range template.Deploys {
		if deploy.Database && (workloadName == deploy.Name || (applyName != "" && workloadName == applyName+"-"+deploy.Name)) {
			return template.Manifest.Name, true, true
		}
	}
	return template.Manifest.Name, false, true
}

// DefaultPlan は、入力が全部既定値のときの計画(画面の「作るもの」の一覧に使う)。
// 既定値の無い変数(自動で作るパスワードなど)には、仮の値を入れる。仮の値は、名前と大きさだけを見るために使い、どこにも保存しない。
func (template Template) DefaultPlan() (Plan, error) {
	values := map[string]string{}
	for _, variable := range template.Variables {
		values[variable.Name] = placeholderValue(variable)
	}
	return template.Expand(values, "project", "")
}

// placeholderValue は、変数の既定値(無ければ、型に合う仮の値)を返す。
func placeholderValue(variable Variable) string {
	switch {
	case variable.Default != nil:
		return *variable.Default
	case variable.Type == VariableInteger && variable.Min != nil:
		return strconv.Itoa(*variable.Min)
	case variable.Type == VariableInteger:
		return "1"
	case variable.Type == VariableBoolean:
		return "false"
	case variable.Type == VariableChoice && len(variable.Options) > 0:
		return variable.Options[0].Value
	default:
		return "x"
	}
}
