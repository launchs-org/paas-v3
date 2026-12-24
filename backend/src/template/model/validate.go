package model

import (
	"fmt"
	"regexp"
	"strings"
)

// specSizes は、small、medium、large が指す大きさ(CPU のミリコアとメモリの MB。v2 と同じ)。
func specSize(spec string) (int, int, bool) {
	switch spec {
	case "small":
		return 250, 256, true
	case "medium":
		return 500, 512, true
	case "large":
		return 1000, 1024, true
	default:
		return 0, 0, false
	}
}

// referencesIn は、文字列に含まれる ${...} の中身を、出てくる順に返す。閉じていなければ「(閉じていない)」を入れる。
func referencesIn(text string) []string {
	var references []string
	for {
		start := strings.Index(text, "${")
		if start < 0 {
			return references
		}
		end := strings.Index(text[start:], "}")
		if end < 0 {
			return append(references, "(閉じていない)")
		}
		references = append(references, text[start+2:start+end])
		text = text[start+end+1:]
	}
}

// Validate は、テンプレートの定義が正しいか(名前の重複、参照先、大きさ、変数の参照)を確かめる。誤りは、読み込みのときに分かるようにする。
func (template Template) Validate() error {
	nameRule := regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)
	variables := map[string]Variable{}
	for _, variable := range template.Variables {
		if !regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`).MatchString(variable.Name) {
			return fmt.Errorf("変数の名前 %q が正しくありません", variable.Name)
		}
		if _, duplicate := variables[variable.Name]; duplicate {
			return fmt.Errorf("変数 %s が重複しています", variable.Name)
		}
		variables[variable.Name] = variable
	}
	volumes, volumeError := namesOf(len(template.Volumes), func(index int) string { return template.Volumes[index].Name }, nameRule, "ボリューム")
	if volumeError != nil {
		return volumeError
	}
	deploys, deployError := namesOf(len(template.Deploys), func(index int) string { return template.Deploys[index].Name }, nameRule, "ワークロード")
	if deployError != nil {
		return deployError
	}
	if len(deploys) == 0 {
		return fmt.Errorf("ワークロード(deploy)がありません")
	}
	for _, deploy := range template.Deploys {
		if checkError := template.validateDeploy(deploy, volumes, variables, deploys); checkError != nil {
			return fmt.Errorf("ワークロード %s: %w", deploy.Name, checkError)
		}
	}
	for _, volume := range template.Volumes {
		if referenceError := checkReferences(volume.SizeMB, variables, deploys); referenceError != nil {
			return fmt.Errorf("ボリューム %s: %w", volume.Name, referenceError)
		}
	}
	return template.validateRoutes()
}

// namesOf は、名前が正しい形で重複していないかを確かめ、名前の集合を返す。
func namesOf(count int, nameAt func(int) string, rule *regexp.Regexp, kind string) (map[string]bool, error) {
	names := map[string]bool{}
	for index := 0; index < count; index++ {
		name := nameAt(index)
		if !rule.MatchString(name) || len(name) > 30 {
			return nil, fmt.Errorf("%sの名前 %q が正しくありません(英小文字で始まり、小文字・数字・- だけの 30 文字以内)", kind, name)
		}
		if names[name] {
			return nil, fmt.Errorf("%s %s が重複しています", kind, name)
		}
		names[name] = true
	}
	return names, nil
}

// checkReferences は、文字列の ${...} が、変数か project.name か service.<ワークロード>.dns のどれかを指しているかを確かめる。
func checkReferences(text string, variables map[string]Variable, deploys map[string]bool) error {
	for _, reference := range referencesIn(text) {
		_, isVariable := variables[reference]
		isService := strings.HasPrefix(reference, "service.") && strings.HasSuffix(reference, ".dns") && deploys[strings.TrimSuffix(strings.TrimPrefix(reference, "service."), ".dns")]
		if !isVariable && !isService && reference != "project.name" {
			return fmt.Errorf("${%s} の参照先がありません", reference)
		}
	}
	return nil
}

// validateDeploy は、ワークロード 1 つの定義を確かめる。
func (template Template) validateDeploy(deploy Deploy, volumes map[string]bool, variables map[string]Variable, deploys map[string]bool) error {
	if _, _, known := specSize(deploy.Spec); !known {
		return fmt.Errorf("spec は small、medium、large のどれかにしてください(%q)", deploy.Spec)
	}
	if deploy.Image == "" {
		return fmt.Errorf("image がありません")
	}
	for _, text := range deploy.texts() {
		if referenceError := checkReferences(text, variables, deploys); referenceError != nil {
			return referenceError
		}
	}
	for _, mount := range deploy.Mounts {
		if !volumes[mount.Volume] {
			return fmt.Errorf("mounts の volume %s がありません", mount.Volume)
		}
	}
	for _, mount := range deploy.ConfigMaps {
		if _, found := template.configMapFile(mount.ConfigMap, mount.Key); !found {
			return fmt.Errorf("configmaps の %s/%s がありません", mount.ConfigMap, mount.Key)
		}
	}
	if filePathError := template.checkFilesOutsideMounts(deploy); filePathError != nil {
		return filePathError
	}
	for _, configMap := range template.ConfigMaps {
		for _, file := range configMap.Files {
			if referenceError := checkReferences(file.Content, variables, deploys); referenceError != nil && !file.Binary {
				return fmt.Errorf("configmap %s/%s: %w", configMap.Name, file.Key, referenceError)
			}
		}
	}
	return nil
}

// configMapFile は、共有の設定ファイルの中の 1 ファイルを探す。
func (template Template) configMapFile(name string, key string) (ConfigMapFile, bool) {
	for _, configMap := range template.ConfigMaps {
		if configMap.Name != name {
			continue
		}
		for _, file := range configMap.Files {
			if file.Key == key {
				return file, true
			}
		}
	}
	return ConfigMapFile{}, false
}

// validateRoutes は、サービスと公開(ルート)の参照先を確かめる。
func (template Template) validateRoutes() error {
	ports := map[string]map[int]bool{}
	for _, service := range template.Services {
		if ports[service.Deploy] == nil {
			ports[service.Deploy] = map[int]bool{}
		}
		for _, port := range service.Ports {
			ports[service.Deploy][port.Port] = true
		}
	}
	for _, rule := range template.Rules {
		if !ports[rule.Deploy][rule.Port] {
			return fmt.Errorf("公開(ingress)の届け先 %s:%d に、サービスのポートがありません", rule.Deploy, rule.Port)
		}
		if !strings.HasPrefix(rule.Path, "/") {
			return fmt.Errorf("公開の path %q は / で始めてください", rule.Path)
		}
	}
	return nil
}

// checkFilesOutsideMounts は、ファイルを、ボリュームをつなぐ場所の下に置いていないかを確かめる(runtime は、つなぎ先の下にファイルを置けない)。
func (template Template) checkFilesOutsideMounts(deploy Deploy) error {
	var paths []string
	for _, file := range deploy.Files {
		paths = append(paths, file.Path)
	}
	for _, mount := range deploy.ConfigMaps {
		paths = append(paths, mount.Path)
	}
	for _, path := range paths {
		for _, mount := range deploy.Mounts {
			if strings.HasPrefix(path, strings.TrimRight(mount.Path, "/")+"/") {
				return fmt.Errorf("ファイル %s が、ボリュームのつなぎ先 %s の下にあります(runtime は置けません)", path, mount.Path)
			}
		}
	}
	return nil
}

// texts は、ワークロードの、${...} を含みうる文字列(イメージ、コマンド、引数、環境変数、ファイルの中身)を返す。
func (deploy Deploy) texts() []string {
	texts := []string{deploy.Image, deploy.Command}
	texts = append(texts, deploy.Args...)
	for _, value := range deploy.Env {
		texts = append(texts, value)
	}
	for _, file := range deploy.Files {
		texts = append(texts, file.Content)
	}
	return texts
}
