// Package templates は、テンプレート(v2 から移したもの。ワークロード、ボリューム、サービス、ルートの定義)の YAML を、バイナリに埋め込む。
package templates

import "embed"

// FS は、テンプレートのフォルダ(<id>/manifest.yaml、<id>/<版>/*.yaml)。
//
//go:embed *
var FS embed.FS
