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
		images = append(images, model.Image{Repository: "p/b", Digest: digest(letter), PushedAt: time.Unix(0, 0)})
	}
	return images, world.check("alive")
}
func (world *fakeWorld) MarkDeleted(context.Context, model.Image) error { return nil }
func (world *fakeWorld) SpecImages(context.Context) ([]string, error) {
	return []string{"localhost:30501/p/b@" + digest("a")}, world.check("specImages")
}
func (world *fakeWorld) PendingRequests(context.Context) ([][]byte, error) {
	return [][]byte{world.sealed}, world.check("pending")
}
func (world *fakeWorld) Repositories(context.Context) (model.Repositories, error) {
	return model.Repositories{}, world.check("repositories")
}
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
	if world.specsErr != nil {
		return nil, world.specsErr
	}
	return world.specs, world.check("specs")
}
func (world *fakeWorld) Delete(_ context.Context, _ string, digestValue string) error {
	world.deleted = append(world.deleted, digestValue[7:8])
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
