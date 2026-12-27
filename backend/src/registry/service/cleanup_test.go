package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// digest は、テスト用の digest。
func digest(letter string) string { return "sha256:" + strings.Repeat(letter, 64) }

// fakeWorld は、DB、runtime、レジストリの代わり。failAt の読み出しは失敗する。
type fakeWorld struct {
	failAt   string
	active   []string
	tenants  []runtime.Tenant
	specs    []runtime.Spec
	specsErr error
	sealed   []byte
	deleted  []string
	// onSpecs は、runtime の版を読むたびに呼ぶ(読んでいる間の変化を作る)。onDelete は、削除のたびに呼ぶ。
	onSpecs  func()
	onDelete func()
	pushedAt time.Time
	busy     bool
	newSpecs []string
}

var errBroken = errors.New("読めません")

func (world *fakeWorld) check(name string) error {
	if world.failAt == name {
		return errBroken
	}
	return nil
}
func (world *fakeWorld) RecordPushed(context.Context, string) error { return world.check("record") }
func (world *fakeWorld) Alive(context.Context) ([]model.Image, error) {
	var images []model.Image
	for _, letter := range []string{"a", "b", "c", "d", "e"} {
		images = append(images, model.Image{Repository: "p/b", Digest: digest(letter), PushedAt: world.pushedAt})
	}
	return images, world.check("alive")
}
func (world *fakeWorld) MarkDeleted(context.Context, model.Image) error { return nil }
func (world *fakeWorld) SpecImages(context.Context) ([]string, error) {
	return append([]string{"localhost:30501/p/b@" + digest("a")}, world.newSpecs...), world.check("specImages")
}
func (world *fakeWorld) PendingRequests(context.Context) ([][]byte, error) {
	return [][]byte{world.sealed}, world.check("pending")
}
func (world *fakeWorld) Repositories(context.Context) (model.Repositories, error) {
	return model.Repositories{Busy: map[string]bool{"p/b": world.busy}}, world.check("repositories")
}
func (world *fakeWorld) VersionsOf(context.Context, string) ([]string, error) { return nil, nil }
func (world *fakeWorld) ActiveTenants(context.Context) ([]string, error) {
	return world.active, world.check("active")
}
func (world *fakeWorld) ListTenants(context.Context) ([]runtime.Tenant, error) {
	return world.tenants, world.check("tenants")
}
func (world *fakeWorld) ListWorkloads(context.Context, string) ([]runtime.Workload, error) {
	return []runtime.Workload{{ID: "w"}}, world.check("workloads")
}
func (world *fakeWorld) ListSpecs(context.Context, string) ([]runtime.Spec, error) {
	if world.onSpecs != nil {
		world.onSpecs()
	}
	if world.specsErr != nil {
		return nil, world.specsErr
	}
	return world.specs, world.check("specs")
}
func (world *fakeWorld) Delete(_ context.Context, _ string, digestValue string) error {
	world.deleted = append(world.deleted, digestValue[7:8])
	if world.onDelete != nil {
		world.onDelete()
	}
	return nil
}
func (world *fakeWorld) Open(sealed []byte) ([]byte, error) { return sealed, world.check("open") }

// newWorld は、a が spec、b が始まる前の実行、c と d が runtime の版(今の版と巻き戻し先)で使われている状態を作る。
func newWorld(test *testing.T) *fakeWorld {
	test.Helper()
	request, marshalError := json.Marshal(runtime.CreatePipelineRequest{Steps: []runtime.PipelineStepInput{{Spec: runtime.SpecInput{Image: "r/p/b@" + digest("b")}}}})
	if marshalError != nil {
		test.Fatal(marshalError)
	}
	return &fakeWorld{active: []string{"t"}, tenants: []runtime.Tenant{{ID: "t"}}, sealed: request,
		specs: []runtime.Spec{{Version: 2, Image: "r/p/b@" + digest("c")}, {Version: 1, Image: "x", ImageDigest: "r/p/b@" + digest("d")}}}
}

// clean は、掃除を 1 回動かす。
func clean(world *fakeWorld) (int, error) {
	parts := Parts{Store: world, Runtime: world, Registry: world, Box: world, Retention: model.Retention{Keep: 1, Grace: time.Hour}, Interval: time.Hour}
	return NewCleanupService(parts, time.Now).Clean(context.Background())
}

// TestClean_使われていないものだけを消す は、spec、始まる前の実行、runtime の版が指すものが残ることを確かめる。
func TestClean_使われていないものだけを消す(test *testing.T) {
	world := newWorld(test)
	deleted, cleanError := clean(world)
	if cleanError != nil || deleted != 1 || !slices.Equal(world.deleted, []string{"e"}) {
		test.Errorf("e だけを消すはずが %v、%v でした", world.deleted, cleanError)
	}
}

// TestClean_分からないときは何も消さない は、どの情報が取れなくても、削除を 1 回も呼ばないことを確かめる。
func TestClean_分からないときは何も消さない(test *testing.T) {
	for _, name := range []string{"record", "alive", "repositories", "pending", "open", "specImages", "active", "tenants", "workloads", "specs"} {
		world := newWorld(test)
		world.failAt = name
		if _, cleanError := clean(world); cleanError == nil || len(world.deleted) != 0 {
			test.Errorf("%s が失敗したら何も消さないはずが %v、%v でした", name, world.deleted, cleanError)
		}
	}
	for name, change := range map[string]func(world *fakeWorld){
		"使っている Tenant が無い": func(world *fakeWorld) { world.tenants = nil },
		"runtime が 500":    func(world *fakeWorld) { world.specsErr = &runtime.Error{Status: 500} },
		"実行の内容が壊れている":      func(world *fakeWorld) { world.sealed = []byte("{") },
	} {
		world := newWorld(test)
		change(world)
		if _, cleanError := clean(world); cleanError == nil || len(world.deleted) != 0 {
			test.Errorf("%s: 何も消さないはずが %v、%v でした", name, world.deleted, cleanError)
		}
	}
}

// TestClean_消えたWorkloadは飛ばす は、一覧の後で消えた Workload の 404 で、掃除を止めないことを確かめる。
func TestClean_消えたWorkloadは飛ばす(test *testing.T) {
	world := newWorld(test)
	world.specsErr = &runtime.Error{Status: 404}
	if _, cleanError := clean(world); cleanError != nil || !slices.Equal(world.deleted, []string{"c", "d", "e"}) {
		test.Errorf("Workload の版だけが外れるはずが %v、%v でした", world.deleted, cleanError)
	}
}

// TestClean_消す直前に確かめ直す は、一覧を作った後の変化で、そのイメージを消さなくなることを確かめる。
// runtime の版は d だけを外し、d と e が一覧に載る状態から始める。
func TestClean_消す直前に確かめ直す(test *testing.T) {
	for name, testCase := range map[string]struct {
		change  func(world *fakeWorld)
		failure bool
	}{
		"ビルドが始まった":          {change: func(world *fakeWorld) { world.busy = true }},
		"同じ digest の再 push": {change: func(world *fakeWorld) { world.pushedAt = time.Unix(100, 0) }},
		"spec が指した":         {change: func(world *fakeWorld) { world.newSpecs = []string{"r/p/b@" + digest("e")} }},
		"始まる前の実行が指した": {change: func(world *fakeWorld) {
			world.sealed = []byte(`{"steps":[{"spec":{"image":"r/p/b@` + digest("e") + `"}}]}`)
			world.newSpecs = []string{"r/p/b@" + digest("b")}
		}},
		"runtime が指した": {change: func(world *fakeWorld) { world.specs = append(world.specs, runtime.Spec{Image: "r/p/b@" + digest("e")}) }},
		"確かめられない":      {change: func(world *fakeWorld) { world.failAt = "specImages" }, failure: true},
	} {
		world := newWorld(test)
		world.specs = world.specs[:1]
		// d を消した直後に変化を起こすと、e は一覧に載ったまま、確かめ直しで外れる。
		world.onDelete = func() { testCase.change(world) }
		deleted, cleanError := clean(world)
		if deleted != 1 || !slices.Equal(world.deleted, []string{"d"}) || (cleanError != nil) != testCase.failure {
			test.Errorf("%s: d だけを消すはずが %v、%v でした", name, world.deleted, cleanError)
		}
	}
}

// TestClean_runtimeを読んでいる間の変化 は、確かめ直しの runtime の読み取りの間に始まったビルドも、見落とさないことを確かめる。
func TestClean_runtimeを読んでいる間の変化(test *testing.T) {
	world := newWorld(test)
	reads := 0
	world.onSpecs = func() {
		// 1 回目は一覧を作る読み取り。2 回目が、確かめ直し。
		if reads++; reads == 2 {
			world.busy = true
		}
	}
	if deleted, cleanError := clean(world); cleanError != nil || deleted != 0 {
		test.Errorf("何も消さないはずが %v、%v でした", world.deleted, cleanError)
	}
}
