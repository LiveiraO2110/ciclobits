package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/dashboard"

	"gorm.io/gorm"
)

type Dashboard struct {
	Obter *usecase.ObterDashboard
}

func NewDashboard(db *gorm.DB) *Dashboard {
	pedidoRepo := repository.NewPedidoRepository(db)
	ordemRepo := repository.NewOrdemProducaoRepository(db)
	estoqueRepo := repository.NewEstoqueRepository(db)
	linhaRepo := repository.NewLinhaProducaoRepository(db)

	return &Dashboard{
		Obter: usecase.NewObterDashboard(pedidoRepo, ordemRepo, estoqueRepo, linhaRepo),
	}
}
