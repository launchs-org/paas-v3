package model

import (
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// TestDefaultReadiness は、HTTP のポートには確認を足し、無いポートを指す確認は外すことを確かめる。
func TestDefaultReadiness(test *testing.T) {
	spec := runtime.SpecInput{Ports: []runtime.Port{{Name: "db", Port: 5432, Protocol: "tcp"}, {Name: "web", Port: 80, Protocol: "http"}}}
	DefaultReadiness(&spec)
	if spec.HealthCheck == nil || spec.HealthCheck.Readiness.Port != "web" {
		test.Fatalf("HTTP のポートの確認がありません: %+v", spec.HealthCheck)
	}
	spec.Ports = spec.Ports[:1]
	PruneHealthCheck(&spec)
	if spec.HealthCheck != nil {
		test.Fatalf("無いポートの確認が残っています: %+v", spec.HealthCheck)
	}
	DefaultReadiness(&spec)
	if spec.HealthCheck != nil {
		test.Fatalf("HTTP でないポートに確認を足しています: %+v", spec.HealthCheck)
	}
}
