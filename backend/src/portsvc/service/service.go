// Package service は、サービス(ワークロードが待ち受けるポートの見え方)を組み立てる。
// runtime には独立した「サービス」は無く、ワークロードの Spec の ports になる。足すと消すは、新しい版の反映になる。
package service

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// RouteAPI は、ルートの読み出し(runtime.Client が満たす)。
type RouteAPI interface {
	ListRoutes(ctx context.Context, tenantID string) ([]runtime.Route, error)
}

// WorkloadMutator は、ワークロードの一覧と変更(workload の service が満たす)。
type WorkloadMutator interface {
	Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (workloadservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]workloadservice.View, error)
}

// Resolver は、名前から IP を引く(net.Resolver が満たす)。
type Resolver interface {
	LookupHost(ctx context.Context, host string) ([]string, error)
}

// lookupTimeout は、IP を引くのを待つ長さ。引けなくても一覧は返すので、短くする。
const lookupTimeout = time.Second

// PortService は、サービスの手順を持つ。
type PortService struct {
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// routes は、ルートの読み出し。
	routes RouteAPI
	// workloads は、ワークロードの変更と一覧。
	workloads WorkloadMutator
	// resolver は、サービスの IP を引く。runtime は IP を持たないので、同じクラスタの DNS に聞く。
	resolver Resolver
}

// NewPortService は、サービスを作る。
func NewPortService(projects ProjectGuard, routes RouteAPI, workloads WorkloadMutator, resolver Resolver) *PortService {
	return &PortService{projects: projects, routes: routes, workloads: workloads, resolver: resolver}
}

// RouteUse は、サービスを使っているルート。
type RouteUse struct {
	// Host と Path は、公開の host と path。
	Host string `json:"host"`
	Path string `json:"path"`
}

// View は、サービス 1 つ。
type View struct {
	// WorkloadID と WorkloadName は、持ち主のワークロード。
	WorkloadID   string `json:"workload_id"`
	WorkloadName string `json:"workload_name"`
	// Name と Port と Protocol は、ポート。
	Name     string `json:"name"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	// Address は、同じプロジェクトの中から呼ぶアドレス(名前:ポート)。
	Address string `json:"address"`
	// IP は、クラスタの中の IP(名前を引けないときは空)。
	IP string `json:"ip"`
	// UsedByRoutes は、このサービスに届けているルート。
	UsedByRoutes []RouteUse `json:"used_by_routes"`
}

// List は、プロジェクトのサービスを、ワークロードごとに並べて返す。
func (svc *PortService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	workloads, listError := svc.workloads.List(ctx, userID, projectID)
	if listError != nil {
		return nil, listError
	}
	routes, routesError := svc.routes.ListRoutes(ctx, project.TenantID)
	if routesError != nil {
		return nil, runtime.ToAppError(routesError)
	}
	views := []View{}
	for _, workload := range workloads {
		address := svc.lookup(ctx, workload.InternalAddress, len(workload.Ports))
		for _, port := range workload.Ports {
			view := View{WorkloadID: workload.ID, WorkloadName: workload.Name, Name: port.Name, Port: port.Port, Protocol: port.Protocol, IP: address,
				Address: fmt.Sprintf("%s:%d", workload.Name, port.Port), UsedByRoutes: []RouteUse{}}
			for _, route := range routes {
				if route.WorkloadID == workload.ID && route.Port == port.Name && route.Status != "deleting" {
					view.UsedByRoutes = append(view.UsedByRoutes, RouteUse{Host: route.Host, Path: route.Path})
				}
			}
			views = append(views, view)
		}
	}
	return views, nil
}

// lookup は、内部の名前の IP を引く。引けない(クラスタの外で動かしている、まだ作られていない)ときは空にする。
func (svc *PortService) lookup(ctx context.Context, internalAddress string, ports int) string {
	if internalAddress == "" || ports == 0 {
		return ""
	}
	host, _, splitError := net.SplitHostPort(internalAddress)
	if splitError != nil {
		host = internalAddress
	}
	limited, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	addresses, lookupError := svc.resolver.LookupHost(limited, host)
	if lookupError != nil || len(addresses) == 0 {
		return ""
	}
	return addresses[0]
}

// Add は、ワークロードにサービス(ポート)を足す。名前と番号の重複は 409。
func (svc *PortService) Add(ctx context.Context, userID string, projectID string, workloadID string, port runtime.Port) error {
	if nameError := workloadmodel.ValidateName(port.Name); nameError != nil {
		_ = nameError
		return apperror.InvalidRequest("サービスの名前は英小文字で始まり、英小文字・数字・- だけの 63 文字以内にしてください")
	}
	if port.Port < 1 || port.Port > 65535 {
		return apperror.InvalidRequest("ポートは 1 〜 65535 の数字で入れてください")
	}
	if port.Protocol != "http" && port.Protocol != "tcp" && port.Protocol != "udp" {
		return apperror.InvalidRequest("通信の種類は http、tcp、udp のどれかにしてください")
	}
	_, mutateError := svc.workloads.Mutate(ctx, userID, projectID, workloadID, func(spec *runtime.SpecInput) error {
		for _, existing := range spec.Ports {
			if existing.Name == port.Name {
				return apperror.Conflict("name_taken", "同じ名前のサービスがすでにあります")
			}
			if existing.Port == port.Port && (existing.Protocol == "udp") == (port.Protocol == "udp") {
				return apperror.Conflict("port_taken", "そのポートのサービスがもうあります")
			}
		}
		spec.Ports = append(spec.Ports, port)
		return nil
	})
	return mutateError
}

// Remove は、ワークロードからサービス(ポート)を消す。ルートが使っているものは、runtime が 409(port_used_by_route)にする。
func (svc *PortService) Remove(ctx context.Context, userID string, projectID string, workloadID string, name string) error {
	_, mutateError := svc.workloads.Mutate(ctx, userID, projectID, workloadID, func(spec *runtime.SpecInput) error {
		kept := make([]runtime.Port, 0, len(spec.Ports))
		for _, existing := range spec.Ports {
			if existing.Name != name {
				kept = append(kept, existing)
			}
		}
		if len(kept) == len(spec.Ports) {
			return apperror.NotFound()
		}
		spec.Ports = kept
		return nil
	})
	return mutateError
}
