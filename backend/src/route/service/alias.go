package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/route/repository"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// adjectives と nouns は、自動で決める名前の部品(空白区切り)。
const (
	adjectives = "quiet brave calm bright swift gentle lucky merry sunny clever fresh mellow tidy warm cosy keen"
	nouns      = "lark otter maple river cedar comet panda finch harbor meadow pebble willow koala dune fern owl"
)

// 後ろの 4 文字には、読み間違えやすい 0 o 1 l を使わない。
const (
	nameLetters = "abcdefghijkmnpqrstuvwxyz23456789"
	nameTail    = 4
)

// pick は、0 以上 length 未満の乱数を返す。
func pick(length int) int {
	number, randomError := rand.Int(rand.Reader, big.NewInt(int64(length)))
	if randomError != nil {
		return 0 // 乱数が読めないのは、まず起きない。名前が重なれば、作るときに 409 になる
	}
	return int(number.Int64())
}

// generateName は、自動で割り当てる公開 URL の名前(例: quiet-lark-4f2c)を作る。
func generateName() string {
	tail := make([]byte, nameTail)
	for index := range tail {
		tail[index] = nameLetters[pick(len(nameLetters))]
	}
	first, second := strings.Fields(adjectives), strings.Fields(nouns)
	return first[pick(len(first))] + "-" + second[pick(len(second))] + "-" + string(tail)
}

// claim は、host をこのプロジェクトのものとして控える。新しく控えたときだけ true。
func (svc *RouteService) claim(ctx context.Context, host string, projectID string) (bool, error) {
	claimed, claimError := svc.hosts.Claim(ctx, host, projectID)
	if errors.Is(claimError, repository.ErrHostTaken) {
		return false, apperror.Conflict("name_taken", "この名前はすでに使われています")
	}
	if claimError != nil {
		return false, apperror.Internal(claimError)
	}
	return claimed, nil
}

// aliasHost は、公開 URL の追加の host を返す(無ければ空)。
func (svc *RouteService) aliasHost(ctx context.Context, projectID string, name string) (string, error) {
	aliases, readError := svc.hosts.Aliases(ctx, projectID)
	if readError != nil {
		return "", apperror.Internal(readError)
	}
	return aliases[name], nil
}

// SetAlias は、公開 URL に追加の名前を付ける。今あるパスを、追加の host にも作る。
func (svc *RouteService) SetAlias(ctx context.Context, userID string, projectID string, name string, alias string) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	view, getError := svc.get(ctx, project.ID, project.TenantID, name)
	if getError != nil {
		return View{}, getError
	}
	if view.Alias != "" {
		return View{}, apperror.Conflict("alias_exists", "追加の URL はもう設定されています。外してから付け直してください")
	}
	if addError := svc.addAlias(ctx, project, view, alias); addError != nil {
		return View{}, addError
	}
	return svc.get(ctx, project.ID, project.TenantID, name)
}

// addAlias は、追加の host を控えて、view のパスをすべて作る。途中で失敗したら、作ったものを戻す。
func (svc *RouteService) addAlias(ctx context.Context, project projectmodel.Project, view View, alias string) error {
	if nameError := ValidateName(alias); nameError != nil {
		return nameError
	}
	host := svc.hostOf(alias)
	if taken, takenError := svc.hosts.Taken(ctx, host); takenError != nil || taken {
		if takenError != nil {
			return apperror.Internal(takenError)
		}
		return apperror.Conflict("name_taken", "この名前はすでに使われています")
	}
	if _, claimError := svc.claim(ctx, host, project.ID); claimError != nil {
		return claimError
	}
	var created []string
	undo := func() {
		for _, routeID := range created {
			_ = svc.runtime.DeleteRoute(ctx, routeID) // 取り消しの失敗は、打つ手が無い(元のエラーを返す)
		}
		_ = svc.hosts.Release(ctx, host)
	}
	for _, path := range view.Paths {
		route, createError := svc.runtime.CreateRoute(ctx, project.TenantID, runtime.CreateRouteRequest{Host: host, Path: path.Path, WorkloadID: path.WorkloadID, Port: path.Port})
		if createError != nil {
			undo()
			return runtime.ToAppError(createError)
		}
		created = append(created, route.ID)
	}
	if saveError := svc.hosts.SaveAlias(ctx, project.ID, view.Name, host); saveError != nil {
		undo()
		return apperror.Internal(saveError)
	}
	return nil
}

// RemoveAlias は、追加の URL を外す。
func (svc *RouteService) RemoveAlias(ctx context.Context, userID string, projectID string, name string) error {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	return svc.dropAlias(ctx, project, name)
}

// dropAlias は、追加の host の Route を消して、記録と控えを消す。追加が無ければ何もしない。
func (svc *RouteService) dropAlias(ctx context.Context, project projectmodel.Project, name string) error {
	host, hostError := svc.aliasHost(ctx, project.ID, name)
	if hostError != nil || host == "" {
		return hostError
	}
	routes, listError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if listError != nil {
		return runtime.ToAppError(listError)
	}
	for _, route := range routes {
		if route.Host != host {
			continue
		}
		if deleteError := svc.runtime.DeleteRoute(ctx, route.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
			return runtime.ToAppError(deleteError)
		}
	}
	if deleteError := svc.hosts.DeleteAlias(ctx, project.ID, name); deleteError != nil {
		return apperror.Internal(deleteError)
	}
	_ = svc.hosts.Release(ctx, host) // 控えが残るだけ
	return nil
}

// twin は、route と同じパスの、追加の host の側の Route を探す(追加の URL が無いか、route が追加の側なら nil)。
func (svc *RouteService) twin(ctx context.Context, project projectmodel.Project, route runtime.Route) (*runtime.Route, error) {
	host, hostError := svc.aliasHost(ctx, project.ID, svc.nameOf(route.Host))
	if hostError != nil || host == "" || host == route.Host {
		return nil, hostError
	}
	routes, listError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if listError != nil {
		return nil, runtime.ToAppError(listError)
	}
	for index := range routes {
		if routes[index].Host == host && routes[index].Path == route.Path {
			return &routes[index], nil
		}
	}
	return nil, nil //nolint:nilnil // 無いことは、エラーではない
}
