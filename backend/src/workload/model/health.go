package model

import (
	"slices"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// PruneHealthCheck は、無くなったポートを指す確認を外す(残すと、runtime が Spec を受け付けない)。
func PruneHealthCheck(spec *runtime.SpecInput) {
	if spec.HealthCheck == nil {
		return
	}
	gone := func(probe *runtime.Probe) bool {
		return probe != nil && probe.Port != "" && !slices.ContainsFunc(spec.Ports, func(port runtime.Port) bool { return port.Name == probe.Port })
	}
	check := *spec.HealthCheck
	if gone(check.Readiness) {
		check.Readiness = nil
	}
	if gone(check.Liveness) {
		check.Liveness = nil
	}
	spec.HealthCheck = &check
	if check.Readiness == nil && check.Liveness == nil {
		spec.HealthCheck = nil
	}
}

// DefaultReadiness は、HTTP のポートがあって確認が無ければ、そのポートで受け付けられるまで「動いている」とみなさないようにする。
// 起動の途中で公開 URL を開いて、つながらないのに「完了」と出ることを防ぐ。
func DefaultReadiness(spec *runtime.SpecInput) {
	PruneHealthCheck(spec)
	if spec.HealthCheck != nil && spec.HealthCheck.Readiness != nil {
		return
	}
	index := slices.IndexFunc(spec.Ports, func(port runtime.Port) bool { return port.Protocol == "http" })
	if index < 0 {
		return
	}
	check := runtime.HealthCheck{}
	if spec.HealthCheck != nil {
		check = *spec.HealthCheck
	}
	check.Readiness = &runtime.Probe{Type: "tcp", Port: spec.Ports[index].Name}
	spec.HealthCheck = &check
}
