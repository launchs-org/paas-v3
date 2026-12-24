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

// Detail は、テンプレートの詳細。
type Detail struct {
	Item
	// Variables は、入力する値の定義。Notes は、作ったあとの案内(${変数} のまま)。Readme は、説明。
	Variables []model.Variable `json:"variables"`
	Notes     string           `json:"notes"`
	Readme    string           `json:"readme"`
	// NeedsName は、公開 URL の名前の入力が要るか(公開するテンプレートか)。
	NeedsName bool `json:"needs_name"`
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
	return Detail{Item: itemOf(template), Variables: variables, Notes: template.Notes, Readme: template.Readme, NeedsName: len(template.Rules) > 0}, nil
}
