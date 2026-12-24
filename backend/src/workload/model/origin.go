package model

// ワークロードの元(どこから作ったか)の種類。
const (
	// OriginImage は、イメージの名前を入れて作ったもの。
	OriginImage = "image"
	// OriginTemplate は、テンプレートから作ったもの。
	OriginTemplate = "template"
	// OriginGitHub は、GitHub のリポジトリから作ったもの。
	OriginGitHub = "github"
)

// Origin は、ワークロードの元。画面の「どこから来たか」に使う。
// 名前から推測せず、作ったときの記録(GitHub の結び付け、テンプレートの適用)から決める。
type Origin struct {
	// Kind は、image、template、github。
	Kind string `json:"kind"`
	// Repository は、GitHub のとき「所有者/名前」。他は空。
	Repository string `json:"repository"`
	// TemplateID と TemplateName は、テンプレートのとき、その ID と画面に出す名前。他は空。
	TemplateID   string `json:"template_id"`
	TemplateName string `json:"template_name"`
}

// ImageOrigin は、元の記録が無いワークロード(イメージの名前を入れて作ったもの)の元。
func ImageOrigin() Origin { return Origin{Kind: OriginImage} }
