package model

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// 入力の上限。
const (
	maxEnvCount     = 200
	maxFileCount    = 50
	maxMountCount   = 10
	maxContentBytes = 1 << 20
	maxHostLength   = 40
	mbPerGiB        = 1024
)

// envNamePattern は、環境変数の名前の形。
var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// EnvVar は、環境変数 1 つ(.env の 1 行)。値は秘密として扱い、応答にもログにも出さない。
type EnvVar struct {
	// Name と Value は、名前と値。
	Name  string `json:"name"`
	Value string `json:"value"`
}

// File は、置く設定ファイル 1 つ。
type File struct {
	// Path は、コンテナの中の絶対パス。Content は、中身。
	Path    string `json:"path"`
	Content string `json:"content"`
}

// PublicAccess は、外への公開(質問 6)。
type PublicAccess struct {
	// Port は、アプリが待ち受けるポート。
	Port int `json:"port"`
	// Host は、公開 URL の名前(<名前>-run.<ドメイン>)。空ならワークロードの名前。
	Host string `json:"host"`
}

// InternalAccess は、同じプロジェクトのほかのワークロードからの通信(質問 7)。
type InternalAccess struct {
	// Port は、待ち受けるポート。Protocol は、tcp か udp。
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}

// Data は、残すデータの置き場所 1 つ(質問 8)。VolumeID があれば既存のボリュームにつなぎ、無ければ SizeMB の新しいボリュームを作る。
type Data struct {
	// Path は、ボリュームをつなぐ、コンテナの中の絶対パス。
	Path string `json:"path"`
	// VolumeID は、既存のボリュームの ID(新しく作るなら空)。
	VolumeID string `json:"volume_id,omitempty"`
	// SizeMB は、新しく作るボリュームの容量(1024 の倍数)。
	SizeMB int `json:"size_mb,omitempty"`
}

// Setup は、画面の質問の答え(リポジトリとブランチは、結び付けの側が持つ)。
// 環境変数と設定ファイルの値を含むので、DB には暗号化して入れ、最初のワークロードを作ったら消す。
type Setup struct {
	// Name は、ワークロードの名前。
	Name string `json:"name"`
	// Folder は、ビルドするフォルダー(質問 2。直下は ".")。
	Folder string `json:"folder"`
	// Method と Dockerfile は、組み立て方(質問 3)。
	Method     BuildMethod `json:"method"`
	Dockerfile string      `json:"dockerfile,omitempty"`
	// Env は、.env(質問 4)。Files は、設定ファイル(質問 5)。
	Env   []EnvVar `json:"env,omitempty"`
	Files []File   `json:"files,omitempty"`
	// Public は、外への公開(質問 6)。Internal は、内部の通信(質問 7)。無ければ nil。
	Public   *PublicAccess   `json:"public,omitempty"`
	Internal *InternalAccess `json:"internal,omitempty"`
	// Data は、データ(質問 8)。
	Data []Data `json:"data,omitempty"`
	// CPUMillis と MemoryMB は、1 台の大きさ。Count は、最初に動かす台数(大きさの質問。0 は 1 台として扱う)。
	CPUMillis int `json:"cpu_millis"`
	MemoryMB  int `json:"memory_mb"`
	Count     int `json:"count"`
	// Launch は、ビルドの後にすること: workload(起動する)、job(ジョブを作る)、spec(spec を保存するだけ)。空は workload。
	Launch string `json:"launch,omitempty"`
	// Command は、job のときに動かすコマンド。
	Command string `json:"command,omitempty"`
}

// PublicPortName は、外へ公開するポートの名前(ルートの届け先に使う)。
const PublicPortName = "web"

// InternalPortName は、内部の通信のポートの名前。
const InternalPortName = "internal"

// Validate は、答えの形を確かめて、既定値を補う。誤りは、利用者にそのまま見せる文で返す。
// ブランチとフォルダーとビルドの方法が、リポジトリの実際の構成に合うかは、workflow を作るときに確かめる。
func (setup *Setup) Validate() error {
	if nameError := workloadmodel.ValidateName(setup.Name); nameError != nil {
		return nameError
	}
	if launchError := setup.validateLaunch(); launchError != nil {
		return launchError
	}
	if sizeError := setup.validateSize(); sizeError != nil {
		return sizeError
	}
	if setup.Folder == "" {
		setup.Folder = "."
	}
	if setup.Method != BuildMethodDockerfile && setup.Method != BuildMethodRailpack {
		return errors.New("組み立て方は dockerfile か railpack にしてください")
	}
	if setup.Method == BuildMethodDockerfile && setup.Dockerfile == "" {
		return errors.New("Dockerfile のパスを入れてください")
	}
	if envError := setup.validateEnv(); envError != nil {
		return envError
	}
	if accessError := setup.validateAccess(); accessError != nil {
		return accessError
	}
	if filesError := setup.validateFiles(); filesError != nil {
		return filesError
	}
	return nil
}

// ビルドの後にすること。
const (
	LaunchWorkload = "workload"
	LaunchJob      = "job"
	LaunchSpec     = "spec"
)

// validateLaunch は、ビルドの後にすることを確かめて、既定値を補う。
func (setup *Setup) validateLaunch() error {
	switch setup.Launch {
	case "":
		setup.Launch = LaunchWorkload
	case LaunchWorkload, LaunchSpec:
	case LaunchJob:
		if strings.TrimSpace(setup.Command) == "" {
			return errors.New("ジョブで動かすコマンドを入れてください")
		}
	default:
		return errors.New("起動のしかたは workload、job、spec のどれかにしてください")
	}
	return nil
}

// validateSize は、大きさと台数の既定値を補い、範囲を確かめる。
func (setup *Setup) validateSize() error {
	if setup.CPUMillis == 0 {
		setup.CPUMillis = workloadmodel.DefaultCPUMillis
	}
	if setup.MemoryMB == 0 {
		setup.MemoryMB = workloadmodel.DefaultMemoryMB
	}
	if setup.Count == 0 {
		setup.Count = 1
	}
	if _, shapeError := workloadmodel.NewShape(setup.CPUMillis, setup.MemoryMB, setup.Count); shapeError != nil {
		return shapeError
	}
	// 作るボリュームは 1 台だけが使えるもの(専有)なので、2 台目からは動けない。
	if setup.Launch == LaunchWorkload && setup.Count > 1 && len(setup.Data) > 0 {
		return errors.New("データを残すワークロードは、1 台で動かしてください")
	}
	return nil
}

// validateEnv は、環境変数の名前と数と大きさを確かめる。
func (setup *Setup) validateEnv() error {
	if len(setup.Env) > maxEnvCount {
		return fmt.Errorf("環境変数は %d 個までです", maxEnvCount)
	}
	seen := map[string]bool{}
	total := 0
	for _, item := range setup.Env {
		if !envNamePattern.MatchString(item.Name) {
			return fmt.Errorf("環境変数の名前 %q は、英字か _ で始まり、英数字と _ だけにしてください", item.Name)
		}
		if seen[item.Name] {
			return fmt.Errorf("環境変数の名前 %q が重なっています", item.Name)
		}
		seen[item.Name] = true
		total += len(item.Name) + len(item.Value)
	}
	if total > maxContentBytes {
		return errors.New("環境変数が大きすぎます")
	}
	return nil
}

// validateAccess は、公開と内部の通信のポートと、公開 URL の名前を確かめて、既定値を補う。
func (setup *Setup) validateAccess() error {
	if setup.Public != nil {
		if !validPort(setup.Public.Port) {
			return errors.New("公開するポートは 1 〜 65535 の数字で入れてください")
		}
		if setup.Public.Host == "" {
			setup.Public.Host = setup.Name
		}
		if ValidateHostName(setup.Public.Host) != nil {
			return errors.New("公開 URL の名前は英小文字で始まり、英小文字・数字・- だけの 40 文字以内にしてください")
		}
	}
	if setup.Internal != nil {
		if !validPort(setup.Internal.Port) {
			return errors.New("内部の通信のポートは 1 〜 65535 の数字で入れてください")
		}
		if setup.Internal.Protocol != "tcp" && setup.Internal.Protocol != "udp" {
			return errors.New("内部の通信の種類は tcp か udp にしてください")
		}
	}
	return nil
}

// validateFileList は、設定ファイルの置き場所の形と、重なりと、全体の大きさを確かめる。
func (setup *Setup) validateFileList() error {
	total := 0
	seen := map[string]bool{}
	for _, file := range setup.Files {
		if !validAbsolutePath(file.Path) {
			return fmt.Errorf("設定ファイルの置き場所 %q は、/ で始まるファイルの場所にしてください", file.Path)
		}
		if seen[file.Path] {
			return fmt.Errorf("設定ファイルの置き場所 %q が重なっています", file.Path)
		}
		seen[file.Path] = true
		total += len(file.Path) + len(file.Content)
	}
	if total > maxContentBytes {
		return errors.New("設定ファイルが大きすぎます")
	}
	return nil
}

// validateFiles は、設定ファイルと、データの置き場所を確かめる(ファイルは、ボリュームをつなぐ場所の下に置けない)。
func (setup *Setup) validateFiles() error {
	if len(setup.Files) > maxFileCount {
		return fmt.Errorf("設定ファイルは %d 個までです", maxFileCount)
	}
	if len(setup.Data) > maxMountCount {
		return fmt.Errorf("データの置き場所は %d 個までです", maxMountCount)
	}
	if listError := setup.validateFileList(); listError != nil {
		return listError
	}
	mounts := map[string]bool{}
	for _, data := range setup.Data {
		if !validAbsolutePath(data.Path) {
			return fmt.Errorf("データの置き場所 %q は、/ で始まるパスにしてください", data.Path)
		}
		if mounts[data.Path] {
			return fmt.Errorf("データの置き場所 %q が重なっています", data.Path)
		}
		mounts[data.Path] = true
		if data.VolumeID == "" && (data.SizeMB <= 0 || data.SizeMB%mbPerGiB != 0) {
			return errors.New("ボリュームの容量は 1024 の倍数(MB)にしてください")
		}
		for _, file := range setup.Files {
			if file.Path == data.Path || strings.HasPrefix(file.Path, strings.TrimSuffix(data.Path, "/")+"/") {
				return fmt.Errorf("設定ファイル %q は、データの置き場所 %q の下に置けません", file.Path, data.Path)
			}
		}
	}
	return nil
}

// validPort は、ポート番号の範囲。
func validPort(port int) bool { return port >= 1 && port <= 65535 }

// validAbsolutePath は、「/」で始まり、「..」や改行を含まない、ファイルかフォルダーの場所か。
func validAbsolutePath(path string) bool {
	if !strings.HasPrefix(path, "/") || path == "/" || len(path) > 1024 || strings.ContainsAny(path, "\n\r\x00") {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == ".." {
			return false
		}
	}
	return true
}

// ValidateHostName は、公開 URL の名前の形(英小文字で始まる、英小文字・数字・- だけの 40 文字以内)を確かめる。
func ValidateHostName(name string) error {
	if nameError := workloadmodel.ValidateName(name); nameError != nil || len(name) > maxHostLength {
		return workloadmodel.ErrName
	}
	return nil
}

// Port は、runtime の Spec に入れるポート 1 つ(名前、番号、種類)。
type Port struct {
	// Name と Port と Protocol は、ポートの名前と番号と種類(http、tcp、udp)。
	Name     string
	Port     int
	Protocol string
}

// Ports は、公開と内部の通信から、Spec に入れるポートを作る。公開のポートは http で、内部の tcp も同じ番号なら、1 つにまとめる。
func (setup Setup) Ports() []Port {
	var ports []Port
	if setup.Public != nil {
		ports = append(ports, Port{Name: PublicPortName, Port: setup.Public.Port, Protocol: "http"})
	}
	if setup.Internal != nil {
		sameAsPublic := setup.Public != nil && setup.Public.Port == setup.Internal.Port && setup.Internal.Protocol == "tcp"
		if !sameAsPublic {
			ports = append(ports, Port{Name: InternalPortName, Port: setup.Internal.Port, Protocol: setup.Internal.Protocol})
		}
	}
	return ports
}

// NewVolumeSizes は、新しく作るボリュームの容量を、Data の順に返す(上限の確認に使う)。
func (setup Setup) NewVolumeSizes() []int {
	var sizes []int
	for _, data := range setup.Data {
		if data.VolumeID == "" {
			sizes = append(sizes, data.SizeMB)
		}
	}
	return sizes
}
