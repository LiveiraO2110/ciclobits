package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/dashboard"

	"gorm.io/gorm"
)

type Dashboard struct {
	Controller *controller.DashboardController
}

func NewDashboard(db *gorm.DB) *Dashboard {
	linhaRepo := repository.NewLinhaProducaoRepository(db)

	return &Dashboard{
		Controller: controller.NewDashboardController(
			usecase.NewObterDashboard(linhaRepo, novoCarregadorCenario(db)),
		),
	}
}
