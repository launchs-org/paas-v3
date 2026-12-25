package model_test

import (
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/src/github/model"
)

// validSetup は、通る答えを返す。
func validSetup() model.Setup {
	return model.Setup{Name: "diary", Folder: ".", Method: model.BuildMethodRailpack}
}

func TestSetupValidate(test *testing.T) {
	cases := []struct {
		name   string
		change func(setup *model.Setup)
		want   string
	}{
		{"最小", func(*model.Setup) {}, ""},
		{"名前が大文字", func(setup *model.Setup) { setup.Name = "Diary" }, "名前"},
		{"CPU が範囲外", func(setup *model.Setup) { setup.CPUMillis = 10 }, "CPU"},
		{"台数が範囲外", func(setup *model.Setup) { setup.Count = -1 }, "台"},
		{"データを残すのに 2 台", func(setup *model.Setup) { setup.Count, setup.Data = 2, []model.Data{{Path: "/data", SizeMB: 1024}} }, "1 台"},
		{"メモリが範囲外", func(setup *model.Setup) { setup.MemoryMB = 10 }, "メモリ"},
		{"知らない組み立て方", func(setup *model.Setup) { setup.Method = "x" }, "組み立て方"},
		{"Dockerfile が空", func(setup *model.Setup) { setup.Method = model.BuildMethodDockerfile }, "Dockerfile"},
		{"環境変数の名前が不正", func(setup *model.Setup) { setup.Env = []model.EnvVar{{Name: "1A", Value: "x"}} }, "環境変数"},
		{"環境変数が重なる", func(setup *model.Setup) { setup.Env = []model.EnvVar{{Name: "A"}, {Name: "A"}} }, "重なって"},
		{"公開のポートが範囲外", func(setup *model.Setup) { setup.Public = &model.PublicAccess{Port: 70000} }, "ポート"},
		{"公開 URL の名前が不正", func(setup *model.Setup) { setup.Public = &model.PublicAccess{Port: 80, Host: "A_b"} }, "公開 URL"},
		{"内部の通信の種類が不正", func(setup *model.Setup) { setup.Internal = &model.InternalAccess{Port: 80, Protocol: "http"} }, "tcp か udp"},
		{"設定ファイルが相対パス", func(setup *model.Setup) { setup.Files = []model.File{{Path: "etc/x", Content: "a"}} }, "/ で始まる"},
		{"設定ファイルに ..", func(setup *model.Setup) { setup.Files = []model.File{{Path: "/etc/../x", Content: "a"}} }, "/ で始まる"},
		{"設定ファイルが重なる", func(setup *model.Setup) { setup.Files = []model.File{{Path: "/a"}, {Path: "/a"}} }, "重なって"},
		{"ボリュームの容量が 1024 の倍数でない", func(setup *model.Setup) { setup.Data = []model.Data{{Path: "/data", SizeMB: 1500}} }, "1024"},
		{"ファイルがデータの置き場所の下", func(setup *model.Setup) {
			setup.Data = []model.Data{{Path: "/data", SizeMB: 1024}}
			setup.Files = []model.File{{Path: "/data/x.conf", Content: "a"}}
		}, "下に置けません"},
		{"環境変数が大きすぎる", func(setup *model.Setup) { setup.Env = []model.EnvVar{{Name: "A", Value: strings.Repeat("x", 2<<20)}} }, "大きすぎ"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			setup := validSetup()
			testCase.change(&setup)
			validateError := setup.Validate()
			if testCase.want == "" {
				if validateError != nil {
					test.Fatalf("通るはずです: %v", validateError)
				}
				if setup.CPUMillis != 250 || setup.MemoryMB != 256 {
					test.Fatalf("既定の大きさが入っていません: %d %d", setup.CPUMillis, setup.MemoryMB)
				}
				return
			}
			if validateError == nil || !strings.Contains(validateError.Error(), testCase.want) {
				test.Fatalf("%q を含む誤りを期待しましたが %v でした", testCase.want, validateError)
			}
		})
	}
}

func TestSetupDefaultsAndPorts(test *testing.T) {
	setup := validSetup()
	setup.Public = &model.PublicAccess{Port: 8000}
	setup.Internal = &model.InternalAccess{Port: 8000, Protocol: "tcp"}
	if validateError := setup.Validate(); validateError != nil {
		test.Fatal(validateError)
	}
	if setup.Public.Host != "diary" {
		test.Errorf("公開 URL の名前の既定はワークロードの名前です: %q", setup.Public.Host)
	}
	if ports := setup.Ports(); len(ports) != 1 || ports[0].Name != model.PublicPortName || ports[0].Protocol != "http" {
		test.Errorf("同じ番号の tcp は 1 つにまとまります: %+v", ports)
	}
	setup.Internal = &model.InternalAccess{Port: 5432, Protocol: "tcp"}
	if ports := setup.Ports(); len(ports) != 2 || ports[1].Name != model.InternalPortName || ports[1].Port != 5432 {
		test.Errorf("別の番号なら 2 つです: %+v", ports)
	}
	setup.Data = []model.Data{{Path: "/a", SizeMB: 1024}, {Path: "/b", VolumeID: "x"}, {Path: "/c", SizeMB: 2048}}
	if sizes := setup.NewVolumeSizes(); len(sizes) != 2 || sizes[0] != 1024 || sizes[1] != 2048 {
		test.Errorf("新しく作る分だけです: %v", sizes)
	}
}

func TestAnalyzeSourceAndExposedPort(test *testing.T) {
	entries := append(sampleEntries(), model.TreeEntry{Path: "node_modules", Type: "tree"}, model.TreeEntry{Path: "node_modules/x/Dockerfile", Type: "blob"},
		model.TreeEntry{Path: "bad'name", Type: "tree"}, model.TreeEntry{Path: ".github", Type: "tree"})
	source := model.AnalyzeSource(entries)
	var paths []string
	for _, folder := range source.Folders {
		paths = append(paths, folder.Path)
	}
	if strings.Join(paths, ",") != ".,frontend,with space" {
		test.Errorf("フォルダーが違います: %v", paths)
	}
	if len(source.Dockerfiles) != 3 {
		test.Errorf("依存の置き場の Dockerfile は含めません: %v", source.Dockerfiles)
	}
	if source.Folders[1].Kinds[0] != "Node.js" && source.Folders[1].Kinds[1] != "Node.js" {
		test.Errorf("種類の推測: %v", source.Folders[1].Kinds)
	}
	if port := model.ExposedPort("FROM x\nEXPOSE 3000/udp\nEXPOSE 8080/tcp 9090\n"); port != 8080 {
		test.Errorf("EXPOSE: %d", port)
	}
	if port := model.ExposedPort("EXPOSE $PORT"); port != 0 {
		test.Errorf("変数は使いません: %d", port)
	}
}

func TestRepositoryImageName(test *testing.T) {
	repository := model.Repository{ID: 42, FullName: "Yui/Recipe-Note"}
	if repository.ImageName() != "ghcr.io/yui/recipe-note/42" {
		test.Errorf("イメージ名は小文字で、番号を含みます: %s", repository.ImageName())
	}
	if (model.Repository{Private: true}).Usable() || (model.Repository{Archived: true}).Usable() || (model.Repository{Permissions: &model.RepositoryPermissions{}}).Usable() {
		test.Errorf("非公開、読み取り専用、書き込めないものは使えません")
	}
	if !(model.Repository{}).Usable() {
		test.Errorf("権限が分からないものは除きません")
	}
}
