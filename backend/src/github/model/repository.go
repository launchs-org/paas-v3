// Package model は、GitHub 連携の値と規則(リポジトリ、workflow、構成の読み取り、9 つの質問の答え、結び付けの状態、OIDC の確認)を持つ。
// DB にも HTTP にも触れない。
package model

import (
	"fmt"
	"strings"
	"time"
)

// ImageHost は、ビルドしたイメージを置くレジストリ。
const ImageHost = "ghcr.io"

// Repository は、利用者のリポジトリ(GitHub の応答の一部)。
type Repository struct {
	// ID は、GitHub の中の番号(作り直すと変わる)。
	ID int64 `json:"id"`
	// FullName は、「所有者/名前」。
	FullName string `json:"full_name"`
	// DefaultBranch は、既定のブランチ。
	DefaultBranch string `json:"default_branch"`
	// Description と Language は、リポジトリの説明と、主な言語(無ければ nil)。PushedAt は、最後に push された時刻(空のリポジトリでは nil)。選ぶときの手がかりに見せる。
	Description *string    `json:"description"`
	Language    *string    `json:"language"`
	PushedAt    *time.Time `json:"pushed_at"`
	// Private は、非公開か(非公開は保留)。
	Private bool `json:"private"`
	// Archived は、読み取り専用にされているか。
	Archived bool `json:"archived"`
	// Permissions は、利用者がそのリポジトリでできること(応答に無ければ nil)。
	Permissions *RepositoryPermissions `json:"permissions,omitempty"`
}

// RepositoryPermissions は、利用者がリポジトリでできること。
type RepositoryPermissions struct {
	// Push は、書き込めるか。
	Push bool `json:"push"`
}

// Writable は、workflow を commit できる見込みがあるか(読み取り専用と、書き込み権限が無いものは除く。権限が分からないものは実際の書き込みで分かる)。
func (repository Repository) Writable() bool {
	return !repository.Archived && (repository.Permissions == nil || repository.Permissions.Push)
}

// Usable は、PaaS が扱えるリポジトリか(公開で、書き込める)。
func (repository Repository) Usable() bool { return !repository.Private && repository.Writable() }

// ImageName は、ビルドしたイメージの名前(タグを除く)。
// リポジトリの番号を含めるので、削除して作り直したリポジトリが、古いパッケージと衝突しない。レジストリの名前は小文字でなければならない。
func (repository Repository) ImageName() string {
	return fmt.Sprintf("%s/%s/%d", ImageHost, strings.ToLower(repository.FullName), repository.ID)
}

// ImageRef は、イメージの名前とコミットから、runtime に送るイメージの参照(名前:コミット)を作る。
func ImageRef(imageName string, commit string) string { return imageName + ":" + commit }
