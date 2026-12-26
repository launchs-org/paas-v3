package model

import (
	"strings"
	"testing"
	"time"
)

// TestRetention_Expired_残すものを消さない は、使われているもの、新しいもの、猶予の中のもの、実行中の登録のものが残ることを確かめる。
func TestRetention_Expired_残すものを消さない(test *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	retention := Retention{Keep: 2, Grace: 24 * time.Hour}
	digest := func(letter string) string { return "sha256:" + strings.Repeat(letter, 64) }
	image := func(repository string, letter string, age time.Duration) Image {
		return Image{Repository: repository, Digest: digest(letter), PushedAt: now.Add(-age)}
	}
	old := 100 * time.Hour
	images := []Image{
		// 登録が残る: 新しい 2 つは残る。
		image("p/live", "1", old+4*time.Hour), image("p/live", "2", old+3*time.Hour), image("p/live", "3", old+2*time.Hour), image("p/live", "4", old+time.Hour),
		// 登録が無い: 使われているもの(digest)と猶予の中だけ残る。
		image("p/gone", "5", old), image("p/gone", "6", old), image("p/gone", "7", time.Hour),
		// tag で指されるリポジトリは、丸ごと残る。
		image("p/tagged", "8", old), image("p/tagged", "9", old),
		// 実行中の登録は、触らない。
		image("p/busy", "a", old+2*time.Hour), image("p/busy", "b", old+time.Hour), image("p/busy", "c", old),
	}
	refs := NewReferences()
	// 別の名前のレジストリで書いても、digest が同じなら使っている。
	refs.Add("", "registry.svc:5000/p/gone@"+digest("5"), "localhost:30501/p/tagged:abc", "docker.io/library/nginx:1", "localhost:30501/p/live@"+digest("1"))
	expired := retention.Expired(images, refs, Repositories{Registered: map[string]bool{"p/live": true, "p/busy": true}, Busy: map[string]bool{"p/busy": true}}, now)
	var got []string
	for _, one := range expired {
		got = append(got, one.Repository+":"+one.Digest[7:8])
	}
	if want := "p/gone:6 p/live:2"; strings.Join(got, " ") != want {
		test.Errorf("消すのは %q のはずが %q でした", want, strings.Join(got, " "))
	}
}
