// Package model は、テンプレート(複数のワークロード、ボリューム、公開の定義と、入力の変数)の読み込み、検証、展開を持つ。
// DB にも runtime にも触れない(純粋な処理)。
package model

// 変数の型。
const (
	VariableString   = "string"
	VariableInteger  = "integer"
	VariablePassword = "password"
	VariableChoice   = "choice"
	VariableBoolean  = "boolean"
)

// Manifest は、テンプレートの、版によらない情報(manifest.yaml)。
type Manifest struct {
	// ID は、URL に使う識別子。
	ID string `yaml:"id" json:"id"`
	// Name と Description は、画面に出す名前と説明。
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	// Icon と Category は、画面の絵の名前と分類。
	Icon     string `yaml:"icon" json:"icon"`
	Category string `yaml:"category" json:"category"`
	// Unavailable は、runtime で動かせないテンプレートの理由(空なら使える)。一覧に出さない。
	Unavailable string `yaml:"unavailable" json:"-"`
}

// Option は、choice の選択肢 1 つ。
type Option struct {
	// Value は、変数に入る値。Label は、画面に出す名前。
	Value string `yaml:"value" json:"value"`
	Label string `yaml:"label" json:"label"`
}

// Variable は、利用者が入力する値 1 つの定義。値は、すべて文字列で受け取り、型に合うかを確かめる。
type Variable struct {
	// Name は、${名前} で参照するときの名前。Label は、入力欄の見出し。
	Name  string `yaml:"name" json:"name"`
	Label string `yaml:"label" json:"label"`
	// Type は、string、integer、password、choice、boolean。
	Type string `yaml:"type" json:"type"`
	// Default は、既定の値(無ければ必須。自動生成の password を除く)。
	Default *string `yaml:"default" json:"default"`
	// Pattern は、string の値が全体で一致すべき正規表現。
	Pattern string `yaml:"pattern" json:"pattern,omitempty"`
	// MinLength と MaxLength は、string と password の文字数の範囲。
	MinLength *int `yaml:"minLength" json:"min_length,omitempty"`
	MaxLength *int `yaml:"maxLength" json:"max_length,omitempty"`
	// Min と Max は、integer の範囲。
	Min *int `yaml:"min" json:"min,omitempty"`
	Max *int `yaml:"max" json:"max,omitempty"`
	// Generate は、password を、入力が無いとき自動で作るか。Length は、その文字数(既定 24)。
	Generate bool `yaml:"generate" json:"generate"`
	Length   *int `yaml:"length" json:"length,omitempty"`
	// Options は、choice の選択肢。
	Options []Option `yaml:"options" json:"options,omitempty"`
}

// Mount は、ワークロードが、テンプレートの中のボリュームをつなぐ指定。
type Mount struct {
	// Volume は、テンプレートの中のボリュームの名前。Path は、コンテナの中のつなぎ先。
	Volume string `yaml:"volume"`
	Path   string `yaml:"path"`
}

// File は、ワークロードに置くファイル。From は、テンプレートのフォルダの中のファイル(読み込むときに Content に置き換わる)。
type File struct {
	// Path は、コンテナの中のパス。Content は、中身(${変数} を含められる)。From は、中身を読むファイル。
	Path    string `yaml:"path"`
	Content string `yaml:"content"`
	From    string `yaml:"from"`
}

// ConfigMapFile は、共有の設定ファイルの中の 1 ファイル(v2 の ConfigMap)。runtime には ConfigMap が無いので、つなぐワークロードのファイルにする。
type ConfigMapFile struct {
	// Key は、ファイルの名前。Content と From は、中身と、中身を読むファイル。
	Key     string `yaml:"key"`
	Content string `yaml:"content"`
	From    string `yaml:"from"`
	// Binary は、UTF-8 の文字として読めないファイル(読み込むときに決まる)。runtime はテキストしか置けないので、つなげない。
	Binary bool `yaml:"-"`
}

// ConfigMap は、共有の設定ファイル。
type ConfigMap struct {
	// Name は、名前。Files は、ファイル。
	Name  string          `yaml:"name"`
	Files []ConfigMapFile `yaml:"files"`
}

// ConfigMapMount は、ワークロードが、共有の設定ファイルの 1 ファイルを、1 つのパスに置く指定。
type ConfigMapMount struct {
	// ConfigMap と Key は、共有の設定ファイルとその中のファイル。Path は、コンテナの中のパス。Mode は、無視する(runtime に権限の指定が無い)。
	ConfigMap string `yaml:"configmap"`
	Key       string `yaml:"key"`
	Path      string `yaml:"path"`
	Mode      string `yaml:"mode"`
}

// Deploy は、ワークロード 1 つの定義(v2 の deploy)。
type Deploy struct {
	// Name は、テンプレートの中の名前。Image は、イメージ。
	Name  string `yaml:"name"`
	Image string `yaml:"image"`
	// Database は、データベースのワークロードか(画面の「データベースにつなぐ」の候補にする。イメージの名前からは推測しない)。
	Database bool `yaml:"database"`
	// Spec は、small、medium、large(CPU とメモリの大きさ)。Replicas は、台数(既定 1)。
	Spec     string `yaml:"spec"`
	Replicas *int   `yaml:"replicas"`
	// FSGroup は、ボリュームの所有グループ。runtime で指定できないので、指定のあるテンプレートは使えない扱いにする。
	FSGroup int `yaml:"fsGroup"`
	// Command と Args は、起動のコマンドと引数。Env は、環境変数。
	Command string            `yaml:"command"`
	Args    []string          `yaml:"args"`
	Env     map[string]string `yaml:"env"`
	// Mounts、Files、ConfigMaps は、ボリューム、ファイル、共有の設定ファイルのつなぎ先。
	Mounts     []Mount          `yaml:"mounts"`
	Files      []File           `yaml:"files"`
	ConfigMaps []ConfigMapMount `yaml:"configmaps"`
}

// Port は、公開するポート 1 つ。
type Port struct {
	// Name は、ポートの名前。Port は、番号。Protocol は、tcp か udp。
	Name     string `yaml:"name"`
	Port     int    `yaml:"port"`
	Protocol string `yaml:"protocol"`
}

// ServiceDef は、ワークロードに付けるサービス(ポート)の定義。
type ServiceDef struct {
	// Deploy は、ワークロードの名前。Ports は、ポート。
	Deploy string `yaml:"deploy"`
	Ports  []Port `yaml:"ports"`
}

// Rule は、公開(ルート)の path ごとの届け先。
type Rule struct {
	// Path は、URL の path。Deploy は、届け先のワークロード。Port は、届け先のポートの番号。
	Path   string `yaml:"path"`
	Deploy string `yaml:"deploy"`
	Port   int    `yaml:"port"`
}

// Volume は、ボリュームの定義。
type Volume struct {
	// Name は、名前。SizeMB は、容量(MB。整数か ${変数})。
	Name   string `yaml:"name"`
	SizeMB string `yaml:"sizeMB"`
}

// Template は、テンプレート 1 つの、ある版の中身。
type Template struct {
	// Manifest は、版によらない情報。
	Manifest Manifest
	// Version は、この版の名前(x.y.z)。Versions は、全部の版(新しい順)。
	Version  string
	Versions []string
	// Readme は、README.md の中身。Notes は、作ったあとに出す案内(${変数} を含められる)。
	Readme string
	Notes  string
	// Variables は、入力する値の定義。
	Variables []Variable
	// Volumes、ConfigMaps、Deploys、Services、Rules は、作るものの定義。
	Volumes    []Volume
	ConfigMaps []ConfigMap
	Deploys    []Deploy
	Services   []ServiceDef
	Rules      []Rule
}
