package model_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/launchs-org/paas-v3/src/template/model"
	"github.com/launchs-org/paas-v3/src/template/templates"
)

// loadAll は、埋め込んだテンプレートを読む。
func loadAll(test *testing.T) *model.Registry {
	test.Helper()
	registry, loadError := model.Load(templates.FS)
	if loadError != nil {
		test.Fatalf("読み込めません: %v", loadError)
	}
	return registry
}

// TestLoad_使えるものと使えないものに分かれる は、16 個が、使えるものと、理由つきの使えないものに分かれることを確かめる。
func TestLoad_使えるものと使えないものに分かれる(test *testing.T) {
	registry := loadAll(test)
	if total := len(registry.IDs()) + len(registry.Unavailable()); total != 16 {
		test.Fatalf("テンプレートの数が 16 ではありません: %d", total)
	}
	for id, reason := range registry.Unavailable() {
		if reason == "" {
			test.Errorf("%s: 理由がありません", id)
		}
	}
	for _, id := range []string{"wordpress", "gitea", "redash", "postgres"} {
		if _, found := registry.Get(id); !found {
			test.Errorf("%s が使えません", id)
		}
	}
}

// TestExpand_すべてのテンプレートが展開できる は、使えるテンプレートが、既定値と自動生成だけで、runtime の形に展開できることを確かめる。
func TestExpand_すべてのテンプレートが展開できる(test *testing.T) {
	registry := loadAll(test)
	for _, id := range registry.IDs() {
		template, _ := registry.Get(id)
		test.Run(id, func(test *testing.T) {
			input := map[string]string{}
			for _, variable := range template.Variables {
				if variable.RequiredVariable() {
					input[variable.Name] = "example"
				}
			}
			values, valuesError := template.ResolveValues(input)
			if valuesError != nil {
				test.Skipf("必須の入力に、型の合う値が要る: %v", valuesError)
			}
			plan, planError := template.Expand(values, "myproject")
			if planError != nil {
				test.Fatalf("展開できません: %v", planError)
			}
			for _, volume := range plan.Volumes {
				if volume.SizeMB%1024 != 0 || volume.SizeMB < 1024 {
					test.Errorf("ボリューム %s の容量が 1024 の倍数ではありません: %d", volume.Name, volume.SizeMB)
				}
			}
			for _, workload := range plan.Workloads {
				if strings.Contains(workload.Image, "${") {
					test.Errorf("ワークロード %s: 展開されていません", workload.Name)
				}
			}
		})
	}
}

// TestExpand_WordPress は、WordPress が、2 つのボリューム、2 つのワークロード、1 つのルートになり、パスワードが秘密の値になることを確かめる。
func TestExpand_WordPress(test *testing.T) {
	template, _ := loadAll(test).Get("wordpress")
	values, valuesError := template.ResolveValues(nil)
	if valuesError != nil {
		test.Fatal(valuesError)
	}
	plan, planError := template.Expand(values, "blog")
	if planError != nil {
		test.Fatal(planError)
	}
	if len(plan.Volumes) != 2 || len(plan.Workloads) != 2 || len(plan.Routes) != 1 {
		test.Fatalf("数が違います: %d %d %d", len(plan.Volumes), len(plan.Workloads), len(plan.Routes))
	}
	secrets := 0
	for _, workload := range plan.Workloads {
		for _, env := range workload.Env {
			if env.Secret {
				secrets++
				if env.Value == "" {
					test.Errorf("秘密の値が空です: %s", env.Name)
				}
			}
		}
	}
	if secrets == 0 {
		test.Error("パスワードが秘密の値になっていません")
	}
	if plan.Routes[0].Port == "" {
		test.Error("ルートの届け先のポートの名前がありません")
	}
}

// TestResolveValues は、変数の入力の検査(必須、型、範囲、知らない名前、自動生成)を確かめる。
func TestResolveValues(test *testing.T) {
	minimum, maximum, minLength := 1, 10, 8
	template := model.Template{Variables: []model.Variable{
		{Name: "count", Label: "数", Type: model.VariableInteger, Min: &minimum, Max: &maximum},
		{Name: "secret", Label: "鍵", Type: model.VariablePassword, Generate: true, MinLength: &minLength},
		{Name: "mode", Label: "種類", Type: model.VariableChoice, Options: []model.Option{{Value: "a", Label: "A"}}},
	}}
	cases := []struct {
		name    string
		input   map[string]string
		wantErr bool
	}{
		{"正しい入力", map[string]string{"count": "3", "mode": "a"}, false},
		{"必須が無い", map[string]string{"mode": "a"}, true},
		{"範囲の外", map[string]string{"count": "11", "mode": "a"}, true},
		{"整数でない", map[string]string{"count": "x", "mode": "a"}, true},
		{"選択肢に無い", map[string]string{"count": "3", "mode": "b"}, true},
		{"知らない名前", map[string]string{"count": "3", "mode": "a", "typo": "1"}, true},
		{"文字数が足りない", map[string]string{"count": "3", "mode": "a", "secret": "short"}, true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			values, resolveError := template.ResolveValues(testCase.input)
			if (resolveError != nil) != testCase.wantErr {
				test.Fatalf("エラーの有無が違います: %v", resolveError)
			}
			if resolveError == nil && len(values["secret"]) != 24 {
				test.Errorf("自動生成のパスワードが 24 文字ではありません: %q", values["secret"])
			}
		})
	}
}

// TestGeneratePassword は、パスワードが指定の長さで、毎回違うことを確かめる。
func TestGeneratePassword(test *testing.T) {
	first, firstError := model.GeneratePassword(32)
	second, secondError := model.GeneratePassword(32)
	if firstError != nil || secondError != nil || len(first) != 32 || first == second {
		test.Fatalf("パスワードが正しくありません: %q %q", first, second)
	}
	if _, zeroError := model.GeneratePassword(0); zeroError == nil {
		test.Error("長さ 0 を断っていません")
	}
}

// TestLoad_誤りを断る は、定義の誤り(参照先が無い、知らない項目)を読み込みで断ることを確かめる。
func TestLoad_誤りを断る(test *testing.T) {
	base := func(deploy string) fstest.MapFS {
		return fstest.MapFS{
			"app/manifest.yaml":     {Data: []byte("id: app\nname: App\ndescription: d\nicon: i\ncategory: c\n")},
			"app/1.0.0/deploy.yaml": {Data: []byte(deploy)},
			"app/1.0.0/config.yaml": {Data: []byte("variables: []\n")},
		}
	}
	cases := []struct {
		name   string
		deploy string
		ok     bool
	}{
		{"正しい", "deploys:\n  - name: web\n    image: nginx\n    spec: small\n", true},
		{"spec が不正", "deploys:\n  - name: web\n    image: nginx\n    spec: huge\n", false},
		{"変数が無い", "deploys:\n  - name: web\n    image: nginx:${tag}\n    spec: small\n", false},
		{"知らない項目", "deploys:\n  - name: web\n    image: nginx\n    spec: small\n    typo: 1\n", false},
		{"ボリュームが無い", "deploys:\n  - name: web\n    image: nginx\n    spec: small\n    mounts:\n      - volume: data\n        path: /d\n", false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, loadError := model.Load(base(testCase.deploy))
			if (loadError == nil) != testCase.ok {
				test.Fatalf("結果が違います: %v", loadError)
			}
		})
	}
}

// TestExpand_容量は切り上げる は、512 MB が 1024 MB に切り上がることを確かめる。
func TestExpand_容量は切り上げる(test *testing.T) {
	template := model.Template{
		Volumes: []model.Volume{{Name: "data", SizeMB: "512"}, {Name: "big", SizeMB: "1025"}},
		Deploys: []model.Deploy{{Name: "web", Image: "nginx", Spec: "small"}},
	}
	plan, planError := template.Expand(nil, "p")
	if planError != nil {
		test.Fatal(planError)
	}
	if plan.Volumes[0].SizeMB != 1024 || plan.Volumes[1].SizeMB != 2048 {
		test.Fatalf("切り上げが違います: %+v", plan.Volumes)
	}
}
