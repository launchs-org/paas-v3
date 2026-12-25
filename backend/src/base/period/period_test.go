package period

import (
	"testing"
	"time"
)

// TestParse は、期間の名前と長さの対応と、知らない名前を断ることを確かめる。
func TestParse(test *testing.T) {
	for name, want := range map[string]time.Duration{"": time.Hour, "1h": time.Hour, "6h": 6 * time.Hour, "24h": 24*time.Hour - time.Minute, "7d": 168 * time.Hour} {
		if got, parseError := Parse(name); parseError != nil || got != want {
			test.Errorf("%q: %v のはずが %v(%v)", name, want, got, parseError)
		}
	}
	for _, name := range []string{"2h", "-1h", "1H", "30d"} {
		if _, parseError := Parse(name); parseError == nil {
			test.Errorf("%q を断りません", name)
		}
	}
}
