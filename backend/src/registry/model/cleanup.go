package model

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Image は、PaaS が push したイメージの記録 1 件。
type Image struct {
	// Repository は、リポジトリ。Digest は、manifest の digest。
	Repository string
	Digest     string
	// PushedAt は、push した実行が終わった時刻。
	PushedAt time.Time
	// SizeBytes は、圧縮後の大きさ(分からなければ 0)。
	SizeBytes int64
}

// digestPattern は、参照の中の digest。
var digestPattern = regexp.MustCompile(`sha256:[0-9a-f]{64}`)

// References は、使われているイメージの参照を集めたもの。
type References struct {
	// digests は、digest で指されているもの。tagged は、digest を持たない参照(tag など)。
	digests map[string]bool
	tagged  []string
}

// NewReferences は、空の集まりを作る。
func NewReferences() *References {
	return &References{digests: map[string]bool{}}
}

// Add は、イメージの参照を足す(空は何もしない)。
func (refs *References) Add(images ...string) {
	for _, image := range images {
		if image == "" {
			continue
		}
		found := digestPattern.FindAllString(image, -1)
		if len(found) == 0 {
			refs.tagged = append(refs.tagged, image)
			continue
		}
		for _, digest := range found {
			refs.digests[digest] = true
		}
	}
}

// Uses は、記録のイメージが使われているかを返す。digest が同じなら、書き方が違っても使っているとみなす。
// digest を持たない参照がそのリポジトリを指すなら、どれを指すか分からないので、リポジトリの全部を使っているとみなす。
func (refs *References) Uses(image Image) bool {
	if refs.digests[image.Digest] {
		return true
	}
	return slices.ContainsFunc(refs.tagged, func(reference string) bool { return strings.Contains(reference, image.Repository) })
}

// Retention は、使われていなくても残す決まり。
type Retention struct {
	// Keep は、登録が残っているリポジトリで、新しい方から残す数。
	Keep int
	// Grace は、push から、消さずに待つ時間。
	Grace time.Duration
}

// Repositories は、掃除の判断に使う、リポジトリの状態。
type Repositories struct {
	// Registered は、ビルドの登録が残っているリポジトリ。Busy は、ビルドが実行中のリポジトリ。
	Registered map[string]bool
	Busy       map[string]bool
}

// Expired は、消してよいイメージを返す。images は、まだ消していない記録の全部。
func (retention Retention) Expired(images []Image, refs *References, repositories Repositories, now time.Time) []Image {
	ordered := slices.Clone(images)
	slices.SortFunc(ordered, func(left Image, right Image) int {
		return cmp.Or(cmp.Compare(left.Repository, right.Repository), right.PushedAt.Compare(left.PushedAt), cmp.Compare(left.Digest, right.Digest))
	})
	var expired []Image
	rank, previous := 0, ""
	for _, image := range ordered {
		if image.Repository != previous {
			rank, previous = 0, image.Repository
		}
		// 使っているものは、残す数に入れない(使っていないものを、新しい順に Keep 個残す)。
		if refs.Uses(image) {
			continue
		}
		rank++
		switch {
		case repositories.Registered[image.Repository] && rank <= retention.Keep:
		case repositories.Busy[image.Repository]:
		case now.Sub(image.PushedAt) < retention.Grace:
		default:
			expired = append(expired, image)
		}
	}
	return expired
}

// overGrace は、容量のために消すときに、push から待つ時間の上限(反映の前のイメージを消さないため)。
const overGrace = time.Hour

// Budget は、容量の対象(Prefix で始まるリポジトリ)と、その合計の上限。
type Budget struct {
	Prefix string
	Limit  int64
}

// Evict は、対象の合計が上限を超える分を、使っていない古いものから選ぶ。残す数の決まりは見ない。
func (retention Retention) Evict(images []Image, refs *References, repositories Repositories, now time.Time, budget Budget) []Image {
	var total int64
	var candidates []Image
	for _, image := range images {
		if !strings.HasPrefix(image.Repository, budget.Prefix) {
			continue
		}
		total += image.SizeBytes
		if !refs.Uses(image) && !repositories.Busy[image.Repository] && now.Sub(image.PushedAt) >= min(retention.Grace, overGrace) {
			candidates = append(candidates, image)
		}
	}
	slices.SortFunc(candidates, func(left Image, right Image) int { return left.PushedAt.Compare(right.PushedAt) })
	var evicted []Image
	for _, image := range candidates {
		if total <= budget.Limit {
			break
		}
		total -= image.SizeBytes
		evicted = append(evicted, image)
	}
	return evicted
}
