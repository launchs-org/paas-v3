// Package platformbuild は、基盤(runtime)でのビルドの部品を、手で組み立てる(DI)。
package platformbuild

import (
	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/config"
	"github.com/launchs-org/paas-v3/src/platformbuild/repository"
	"github.com/launchs-org/paas-v3/src/platformbuild/service"
	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"
)

// Wire は、登録の保存先と、実行の組み立ての部品を作る。
func Wire(database *gorm.DB, images *registrymodel.Registry, settings config.Registry, capacity service.Capacity) (*repository.BuildRepository, *service.Planner) {
	store := repository.NewBuildRepository(database)
	planner := service.NewPlanner(store, images, service.Settings{FetchImage: settings.FetchImage, BuildImage: settings.BuildImage, PushImage: settings.PushImage,
		RailpackFrontend: settings.RailpackFrontend,
		CPUMillis:        settings.CPUMillis, MemoryMB: settings.MemoryMB, TimeoutSeconds: settings.TimeoutSeconds, Insecure: settings.Insecure,
		MaxImageBytes: settings.MaxImageBytes, Capacity: capacity})
	return store, planner
}
