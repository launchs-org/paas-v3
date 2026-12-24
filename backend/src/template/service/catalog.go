package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/template/model"
)

// Summary は、テンプレートが何を作るかの要約(画面に出す)。
type Summary struct {
	// Workloads、Volumes は、作る数。Routes は、公開の path の数。
	Workloads int `json:"workloads"`
	Volumes   int `json:"volumes"`
	Routes    int `json:"routes"`
}

// Item は、テンプレートの一覧の 1 件。
type Item struct {
	// Manifest は、名前、説明、アイコン、分類。
	model.Manifest
	// Version は、最新の版。Summary は、何を作るか。
	Version string  `json:"version"`
	Summary Summary `json:"summary"`
}

// DetailWorkload は、テンプレートが作るワークロード 1 つ(画面の「作るもの」と「詳しい設定」に使う)。
// 環境変数は名前だけ、設定ファイルは場所だけを返す(値と中身は含めない。秘密のパスワードが入るため)。
type DetailWorkload struct {
	// Name は、テンプレートの中の名前(「詳しい設定」の overrides のキー)。
	Name string `json:"name"`
	// CPU はコア、MemoryMB は MB(既定の大きさ)。
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// EnvNames と FilePaths は、環境変数の名前と、設定ファイルの場所。
	EnvNames  []string `json:"env_names"`
	FilePaths []string `json:"file_paths"`
	// Ports は、サービス(同じプロジェクトの中から届くポート)。
	Ports []DetailPort `json:"ports"`
	// Database は、データベースのワークロードか。
	Database bool `json:"database"`
}

// DetailPort は、ワークロードのポート 1 つ。
type DetailPort struct {
	// Name は、ポートの名前。Port は、番号。Protocol は、http、tcp、udp。
	Name     string `json:"name"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}

// DetailVolume は、テンプレートが作るボリューム 1 つ。
type DetailVolume struct {
	// Name は、テンプレートの中の名前(overrides のキー)。SizeMB は、既定の容量(MB。1024 の倍数)。
	Name   string `json:"name"`
	SizeMB int    `json:"size_mb"`
}

// Detail は、テンプレートの詳細。
type Detail struct {
	Item
	// Variables は、入力する値の定義。Notes は、作ったあとの案内(${変数} のまま)。Readme は、説明。
	Variables []model.Variable `json:"variables"`
	Notes     string           `json:"notes"`
	Readme    string           `json:"readme"`
	// NeedsName は、公開 URL の名前の入力が要るか(公開するテンプレートか)。
	NeedsName bool `json:"needs_name"`
	// Workloads と Volumes は、作るものの中身(既定の大きさと容量は、入力がすべて既定値のとき)。
	Workloads []DetailWorkload `json:"workloads"`
	Volumes   []DetailVolume   `json:"volumes"`
}

// itemOf は、テンプレートを一覧の 1 件にする。
func itemOf(template model.Template) Item {
	return Item{Manifest: template.Manifest, Version: template.Version,
		Summary: Summary{Workloads: len(template.Deploys), Volumes: len(template.Volumes), Routes: len(template.Rules)}}
}

// Catalog は、使えるテンプレートの一覧を返す。runtime で動かせないものは、出さない。
func (svc *TemplateService) Catalog(_ context.Context) []Item {
	items := []Item{}
	for _, id := range svc.registry.IDs() {
		template, _ := svc.registry.Get(id)
		items = append(items, itemOf(template))
	}
	return items
}

// Detail は、テンプレートの詳細を返す。無ければ 404。
func (svc *TemplateService) Detail(_ context.Context, id string) (Detail, error) {
	template, found := svc.registry.Get(id)
	if !found {
		return Detail{}, apperror.NotFound()
	}
	variables := template.Variables
	if variables == nil {
		variables = []model.Variable{}
	}
	detail := Detail{Item: itemOf(template), Variables: variables, Notes: template.Notes, Readme: template.Readme, NeedsName: len(template.Rules) > 0,
		Workloads: []DetailWorkload{}, Volumes: []DetailVolume{}}
	plan, planError := template.DefaultPlan()
	if planError != nil {
		return Detail{}, apperror.Internal(planError)
	}
	databases := map[string]bool{}
	for _, deploy := range template.Deploys {
		databases[deploy.Name] = deploy.Database
	}
	for _, workload := range plan.Workloads {
		item := DetailWorkload{Name: workload.Name, CPU: float64(workload.CPUMillis) / 1000, MemoryMB: workload.MemoryMB, EnvNames: []string{}, FilePaths: []string{}, Ports: []DetailPort{}, Database: databases[workload.Name]}
		for _, env := range workload.Env {
			item.EnvNames = append(item.EnvNames, env.Name)
		}
		for _, file := range workload.Files {
			item.FilePaths = append(item.FilePaths, file.Path)
		}
		for _, port := range workload.Ports {
			item.Ports = append(item.Ports, DetailPort(port))
		}
		detail.Workloads = append(detail.Workloads, item)
	}
	for _, volume := range plan.Volumes {
		detail.Volumes = append(detail.Volumes, DetailVolume{Name: volume.Name, SizeMB: volume.SizeMB})
	}
	return detail, nil
}
