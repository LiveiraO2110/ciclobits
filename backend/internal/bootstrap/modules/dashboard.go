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
	pedidoRepo := repository.NewPedidoRepository(db)
	ordemRepo := repository.NewOrdemProducaoRepository(db)
	estoqueRepo := repository.NewEstoqueRepository(db)
	linhaRepo := repository.NewLinhaProducaoRepository(db)

	return &Dashboard{
		Controller: controller.NewDashboardController(
			usecase.NewObterDashboard(pedidoRepo, ordemRepo, estoqueRepo, linhaRepo),
		),
	}
}
