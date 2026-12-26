// Package model は、公開 URL(ルート)の値の規則を持つ。
package model

import (
	"errors"

	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// maxNameLength は、公開 URL の名前の長さの上限。
const maxNameLength = 40

// 公開 URL の名前の誤り。
var (
	// ErrNameShape は、使えない文字があるとき。
	ErrNameShape = errors.New("公開 URL の名前は英小文字で始まり、英小文字・数字・- だけの 40 文字以内にしてください")
	// ErrNameLength は、長すぎるとき。
	ErrNameLength = errors.New("公開 URL の名前は 40 文字以内にしてください")
)

// ValidateName は、公開 URL の名前の形(英小文字で始まる、英小文字・数字・- だけ)を確かめる。
// 公開 URL を作る所と、後で作る名前を預かる所(ビルドの登録)で、同じ決まりを使う。
func ValidateName(name string) error {
	if nameError := workloadmodel.ValidateName(name); nameError != nil {
		return ErrNameShape
	}
	if len(name) > maxNameLength {
		return ErrNameLength
	}
	return nil
}
