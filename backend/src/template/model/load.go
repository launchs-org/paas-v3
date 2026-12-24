package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Registry は、読み込んだテンプレートの一覧。
type Registry struct {
	// byID は、id → 最新の版のテンプレート。
	byID map[string]Template
	// ids は、使えるテンプレートの id(昇順)。
	ids []string
	// unavailable は、使えないテンプレートの id → 理由。
	unavailable map[string]string
}

// configFile は、config.yaml の中身。
type configFile struct {
	Variables []Variable `yaml:"variables"`
	Notes     string     `yaml:"notes"`
}

// decode は、YAML を、知らない項目を断って読む。空のファイルは、何も入れずに通す。
func decode(content []byte, destination any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if decodeError := decoder.Decode(destination); decodeError != nil && !errors.Is(decodeError, io.EOF) {
		return decodeError
	}
	return nil
}

// Load は、埋め込んだフォルダから、すべてのテンプレートを読み込んで検証する。
func Load(root fs.FS) (*Registry, error) {
	entries, readError := fs.ReadDir(root, ".")
	if readError != nil {
		return nil, fmt.Errorf("テンプレートのフォルダを読めません: %w", readError)
	}
	registry := &Registry{byID: map[string]Template{}, unavailable: map[string]string{}}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		template, loadError := loadTemplate(root, entry.Name())
		if loadError != nil {
			return nil, fmt.Errorf("テンプレート %s: %w", entry.Name(), loadError)
		}
		if reason := template.unavailableReason(); reason != "" {
			registry.unavailable[template.Manifest.ID] = reason
			continue
		}
		registry.byID[template.Manifest.ID] = template
		registry.ids = append(registry.ids, template.Manifest.ID)
	}
	sort.Strings(registry.ids)
	return registry, nil
}

// unavailableReason は、このテンプレートが runtime で動かせない理由(動かせるなら空)。
// manifest に書いた理由が先で、書いていなくても、ボリュームの所有グループ(fsGroup)の指定があれば使えない扱いにする。
func (template Template) unavailableReason() string {
	if template.Manifest.Unavailable != "" {
		return template.Manifest.Unavailable
	}
	for _, configMap := range template.ConfigMaps {
		for _, file := range configMap.Files {
			if file.Binary {
				return "バイナリのファイル(" + file.Key + ")を置く必要がありますが、runtime はテキストのファイルしか置けないため、動かせません"
			}
		}
	}
	for _, deploy := range template.Deploys {
		if deploy.FSGroup != 0 {
			return "ボリュームの所有グループ(fsGroup)の指定が要りますが、runtime に無いため、動かせません"
		}
	}
	return ""
}

// IDs は、使えるテンプレートの id を昇順で返す。
func (registry *Registry) IDs() []string { return append([]string(nil), registry.ids...) }

// Get は、id のテンプレート(最新の版)を返す。
func (registry *Registry) Get(id string) (Template, bool) {
	template, found := registry.byID[id]
	return template, found
}

// Unavailable は、使えないテンプレートの id と理由を返す。
func (registry *Registry) Unavailable() map[string]string {
	copied := map[string]string{}
	for id, reason := range registry.unavailable {
		copied[id] = reason
	}
	return copied
}

// loadTemplate は、テンプレート 1 つの、最新の版を読み込む。
func loadTemplate(root fs.FS, id string) (Template, error) {
	var manifest Manifest
	content, readError := fs.ReadFile(root, path.Join(id, "manifest.yaml"))
	if readError != nil {
		return Template{}, fmt.Errorf("manifest.yaml を読めません: %w", readError)
	}
	if decodeError := decode(content, &manifest); decodeError != nil {
		return Template{}, fmt.Errorf("manifest.yaml: %w", decodeError)
	}
	if manifest.ID != id {
		return Template{}, fmt.Errorf("manifest の id(%s)がフォルダの名前と違います", manifest.ID)
	}
	versions, versionsError := listVersions(root, id)
	if versionsError != nil {
		return Template{}, versionsError
	}
	template := Template{Manifest: manifest, Version: versions[0], Versions: versions}
	if readme, readmeError := fs.ReadFile(root, path.Join(id, "README.md")); readmeError == nil {
		template.Readme = string(readme)
	}
	if loadError := loadVersion(root, path.Join(id, versions[0]), &template); loadError != nil {
		return Template{}, fmt.Errorf("版 %s: %w", versions[0], loadError)
	}
	if validateError := template.Validate(); validateError != nil {
		return Template{}, validateError
	}
	return template, nil
}

// listVersions は、テンプレートのフォルダの中の版(x.y.z)を、新しい順に返す。
func listVersions(root fs.FS, id string) ([]string, error) {
	entries, readError := fs.ReadDir(root, id)
	if readError != nil {
		return nil, fmt.Errorf("フォルダを読めません: %w", readError)
	}
	var versions []string
	for _, entry := range entries {
		if entry.IsDir() && len(strings.Split(entry.Name(), ".")) == 3 {
			versions = append(versions, entry.Name())
		}
	}
	if len(versions) == 0 {
		return nil, errors.New("版のフォルダがありません")
	}
	sort.Slice(versions, func(left int, right int) bool { return compareVersions(versions[left], versions[right]) > 0 })
	return versions, nil
}

// compareVersions は、x.y.z の版を数字で比べる(左が新しければ正)。
func compareVersions(left string, right string) int {
	leftParts, rightParts := strings.Split(left, "."), strings.Split(right, ".")
	for index := 0; index < 3; index++ {
		leftNumber, _ := strconv.Atoi(leftParts[index])
		rightNumber, _ := strconv.Atoi(rightParts[index])
		if leftNumber != rightNumber {
			return leftNumber - rightNumber
		}
	}
	return 0
}

// readOptional は、版のフォルダの中のファイルを読む(無ければ nil)。
func readOptional(root fs.FS, folder string, name string) ([]byte, error) {
	content, readError := fs.ReadFile(root, path.Join(folder, name))
	if errors.Is(readError, fs.ErrNotExist) {
		return nil, nil
	}
	return content, readError
}

// loadVersion は、版のフォルダの YAML(config、volumes、configmaps、deploy、service、ingress)を読み、files/ の中身を取り込む。
func loadVersion(root fs.FS, folder string, template *Template) error {
	var config configFile
	var volumes struct {
		Volumes []Volume `yaml:"volumes"`
	}
	var configMaps struct {
		ConfigMaps []ConfigMap `yaml:"configmaps"`
	}
	var deploys struct {
		Deploys []Deploy `yaml:"deploys"`
	}
	var services struct {
		Services []ServiceDef `yaml:"services"`
	}
	var ingress struct {
		Rules []Rule `yaml:"rules"`
	}
	targets := []struct {
		name   string
		target any
	}{{"config.yaml", &config}, {"volumes.yaml", &volumes}, {"configmaps.yaml", &configMaps}, {"deploy.yaml", &deploys}, {"service.yaml", &services}, {"ingress.yaml", &ingress}}
	for _, item := range targets {
		content, readError := readOptional(root, folder, item.name)
		if readError != nil {
			return fmt.Errorf("%s を読めません: %w", item.name, readError)
		}
		if content == nil {
			continue
		}
		if decodeError := decode(content, item.target); decodeError != nil {
			return fmt.Errorf("%s: %w", item.name, decodeError)
		}
	}
	template.Variables, template.Notes = config.Variables, config.Notes
	template.Volumes, template.ConfigMaps, template.Deploys = volumes.Volumes, configMaps.ConfigMaps, deploys.Deploys
	template.Services, template.Rules = services.Services, ingress.Rules
	return inlineFiles(root, folder, template)
}

// inlineFiles は、from で指したファイルを読み込んで、中身(Content)にする。UTF-8 でないものは、Binary の印を付ける。
func inlineFiles(root fs.FS, folder string, template *Template) error {
	for deployIndex := range template.Deploys {
		files := template.Deploys[deployIndex].Files
		for fileIndex := range files {
			if files[fileIndex].From == "" {
				continue
			}
			content, readError := fs.ReadFile(root, path.Join(folder, files[fileIndex].From))
			if readError != nil {
				return fmt.Errorf("%s を読めません: %w", files[fileIndex].From, readError)
			}
			files[fileIndex].Content, files[fileIndex].From = string(content), ""
		}
	}
	for mapIndex := range template.ConfigMaps {
		files := template.ConfigMaps[mapIndex].Files
		for fileIndex := range files {
			if files[fileIndex].From == "" {
				continue
			}
			content, readError := fs.ReadFile(root, path.Join(folder, files[fileIndex].From))
			if readError != nil {
				return fmt.Errorf("%s を読めません: %w", files[fileIndex].From, readError)
			}
			files[fileIndex].Content, files[fileIndex].From = string(content), ""
			files[fileIndex].Binary = !utf8.Valid(content) || bytes.IndexByte(content, 0) >= 0
		}
	}
	return nil
}
