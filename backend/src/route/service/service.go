// Package service は、ルート(公開 URL)を組み立てる。
// runtime の Route は「host + path → ワークロードとポート」1 件ずつなので、host ごとにまとめて返す。
// host は <名前>-run.<APP_DOMAIN> だけで、全体で一意(runtime が、他のプロジェクトの host を 409 にする)。
package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
	workloadrepo "github.com/launchs-org/paas-v3/src/workload/repository"
)

// hostSuffix は、host の名前の後ろに付ける決まった文字。
const hostSuffix = "-run."

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// RouteAPI は、ルートが使う runtime の API(runtime.Client が満たす)。
type RouteAPI interface {
	CreateRoute(ctx context.Context, tenantID string, request runtime.CreateRouteRequest) (runtime.Route, error)
	ListRoutes(ctx context.Context, tenantID string) ([]runtime.Route, error)
	GetRoute(ctx context.Context, routeID string) (runtime.Route, error)
	UpdateRoute(ctx context.Context, routeID string, request runtime.UpdateRouteRequest) (runtime.Route, error)
	DeleteRoute(ctx context.Context, routeID string) error
	RouteAccessLogs(ctx context.Context, routeID string, query runtime.AccessLogQuery) ([]runtime.AccessLogEntry, string, error)
}

// WorkloadStore は、ワークロードの台帳の読み出し(repository が満たす)。
type WorkloadStore interface {
	Find(ctx context.Context, projectID string, workloadID string) (workloadrepo.Entry, error)
	List(ctx context.Context, projectID string) ([]workloadrepo.Entry, error)
}

// HostStore は、公開 URL の名前の控え(repository が満たす)。
type HostStore interface {
	Claim(ctx context.Context, host string, projectID string) (bool, error)
	Taken(ctx context.Context, host string) (bool, error)
	Release(ctx context.Context, host string) error
	Aliases(ctx context.Context, projectID string) (map[string]string, error)
	SaveAlias(ctx context.Context, projectID string, name string, host string) error
	DeleteAlias(ctx context.Context, projectID string, name string) error
}

// RouteService は、ルートの手順を持つ。
type RouteService struct {
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// runtime は、runtime の API。
	runtime RouteAPI
	// workloads は、届け先のワークロードの確認。
	workloads WorkloadStore
	// hosts は、公開 URL の名前の控え。
	hosts HostStore
	// appDomain と urlScheme は、公開 URL の組み立てに使う。
	appDomain string
	urlScheme string
	// clock は、今の時刻(アクセスログの期間に使う)。
	clock func() time.Time
}

// Settings は、公開 URL の組み立てに使う設定。
type Settings struct {
	// AppDomain は、host の後ろのドメイン。URLScheme は、http か https。
	AppDomain string
	URLScheme string
	// Clock は、今の時刻。
	Clock func() time.Time
}

// HostTaken は、公開 URL の名前を、どこかのプロジェクトが使っているかを返す(テンプレートの適用の前の確認に使う)。
func (svc *RouteService) HostTaken(ctx context.Context, name string) (bool, error) {
	taken, takenError := svc.hosts.Taken(ctx, svc.hostOf(name))
	if takenError != nil {
		return false, apperror.Internal(takenError)
	}
	return taken, nil
}

// NewRouteService は、サービスを作る。
func NewRouteService(projects ProjectGuard, api RouteAPI, workloads WorkloadStore, hosts HostStore, settings Settings) *RouteService {
	return &RouteService{projects: projects, runtime: api, workloads: workloads, hosts: hosts, appDomain: settings.AppDomain, urlScheme: settings.URLScheme, clock: settings.Clock}
}

// Target は、公開 URL の path 1 件と、その届け先。
type Target struct {
	// Name は、公開 URL の名前。Path は、パス。
	Name string
	Path string
	// WorkloadID と Port は、届け先のワークロードとポートの名前。
	WorkloadID string
	Port       string
	// Alias は、作るときに付ける追加の名前(空なら付けない)。
	Alias string
}

// PathView は、ルートの中の path 1 件(届け先)。
type PathView struct {
	// ID は、runtime の Route の ID(path の付け替えと削除に使う)。
	ID string `json:"id"`
	// Path は、パスの前方一致。
	Path string `json:"path"`
	// WorkloadID と WorkloadName と Port は、届け先。
	WorkloadID   string `json:"workload_id"`
	WorkloadName string `json:"workload_name"`
	Port         string `json:"port"`
	// Status は、creating、ready、deleting。Reason は、その理由。
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// View は、ルート(host 1 つ)と、その下の path の一覧。
type View struct {
	// Name は、公開 URL の名前(host の <名前> の部分)。
	Name string `json:"name"`
	// Host と URL は、公開する host と URL。
	Host string `json:"host"`
	URL  string `json:"url"`
	// Alias と AliasURL は、利用者が付けた追加の host と URL(無ければ空)。
	Alias    string `json:"alias"`
	AliasURL string `json:"alias_url"`
	// Paths は、path ごとの届け先。
	Paths []PathView `json:"paths"`
}

// hostOf は、公開 URL の名前から host を作る。
func (svc *RouteService) hostOf(name string) string { return name + hostSuffix + svc.appDomain }

// nameOf は、host から公開 URL の名前を取り出す(この形でなければ host をそのまま返す)。
func (svc *RouteService) nameOf(host string) string {
	return strings.TrimSuffix(host, hostSuffix+svc.appDomain)
}

// group は、runtime の Route を host ごとにまとめる。host と path の順に並べる。
func (svc *RouteService) group(routes []runtime.Route, names map[string]string, aliases map[string]string) []View {
	byHost := map[string]*View{}
	var hosts []string
	// 追加の host の Route は、同じパスの写しなので、1 件の公開 URL にまとめて、別には出さない。
	extra := map[string]bool{}
	for _, host := range aliases {
		extra[host] = true
	}
	for _, route := range routes {
		if route.Status == "deleting" || extra[route.Host] {
			continue
		}
		view, found := byHost[route.Host]
		if !found {
			view = &View{Name: svc.nameOf(route.Host), Host: route.Host, URL: svc.urlScheme + "://" + route.Host + "/", Paths: []PathView{}}
			byHost[route.Host] = view
			hosts = append(hosts, route.Host)
		}
		pathView := PathView{ID: route.ID, Path: route.Path, WorkloadID: route.WorkloadID, WorkloadName: names[route.WorkloadID], Port: route.Port, Status: route.Status}
		if route.Reason != nil {
			pathView.Reason = *route.Reason
		}
		view.Paths = append(view.Paths, pathView)
	}
	sort.Strings(hosts)
	views := make([]View, 0, len(hosts))
	for _, host := range hosts {
		if alias := aliases[byHost[host].Name]; alias != "" {
			byHost[host].Alias, byHost[host].AliasURL = alias, svc.urlScheme+"://"+alias+"/"
		}
		sort.Slice(byHost[host].Paths, func(left int, right int) bool { return byHost[host].Paths[left].Path < byHost[host].Paths[right].Path })
		views = append(views, *byHost[host])
	}
	return views
}

// workloadNames は、プロジェクトのワークロードの ID と名前の対応を返す。
func (svc *RouteService) workloadNames(ctx context.Context, projectID string) (map[string]string, error) {
	entries, listError := svc.workloads.List(ctx, projectID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	names := map[string]string{}
	for _, entry := range entries {
		names[entry.ID] = entry.Name
	}
	return names, nil
}

// List は、プロジェクトのルートを host ごとにまとめて返す。
func (svc *RouteService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	routes, listError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if listError != nil {
		return nil, runtime.ToAppError(listError)
	}
	names, namesError := svc.workloadNames(ctx, project.ID)
	if namesError != nil {
		return nil, namesError
	}
	aliases, aliasError := svc.hosts.Aliases(ctx, project.ID)
	if aliasError != nil {
		return nil, apperror.Internal(aliasError)
	}
	return svc.group(routes, names, aliases), nil
}

// checkTarget は、届け先のワークロードが、このプロジェクトのものかを確かめる。他のプロジェクトのものは 404。
func (svc *RouteService) checkTarget(ctx context.Context, projectID string, workloadID string) error {
	_, findError := svc.workloads.Find(ctx, projectID, workloadID)
	if errors.Is(findError, workloadrepo.ErrNotFound) {
		return apperror.NotFound()
	}
	if findError != nil {
		return apperror.Internal(findError)
	}
	return nil
}

// ValidateName は、公開 URL の名前の形(英小文字で始まる、英小文字・数字・- だけ)を確かめる。
func ValidateName(name string) error {
	if nameError := workloadmodel.ValidateName(name); nameError != nil {
		return apperror.InvalidRequest("公開 URL の名前は英小文字で始まり、英小文字・数字・- だけの 40 文字以内にしてください")
	}
	if len(name) > 40 {
		return apperror.InvalidRequest("公開 URL の名前は 40 文字以内にしてください")
	}
	return nil
}
