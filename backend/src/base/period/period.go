// Package period は、グラフと記録の画面が使う「直前のどれだけを見るか」の決まりを持つ。
// 時刻そのものでなく長さの名前で受け取るのは、画面が数秒ごとに読み直しても、同じ問い合わせのままにするため。
package period

import (
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// safetyMargin は、24 時間から引く余裕。runtime は、24 時間より少しでも前からの範囲を粗いまとめから作るので、
// 問い合わせが届くまでの遅れで、そちらに切り替わらないようにする。
const safetyMargin = time.Minute

// Parse は、期間の名前(1h、6h、24h、7d)を長さにする。空なら 1 時間。それ以外は、入力の間違い。
func Parse(name string) (time.Duration, error) {
	switch name {
	case "", "1h":
		return time.Hour, nil
	case "6h":
		return 6 * time.Hour, nil
	case "24h":
		return 24*time.Hour - safetyMargin, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	default:
		return 0, apperror.InvalidRequest("range は 1h、6h、24h、7d のどれかにしてください")
	}
}
