package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/necessidade"

	"gorm.io/gorm"
)

type Necessidade struct {
	Controller *controller.NecessidadeController
}

func NewNecessidade(db *gorm.DB) *Necessidade {
	pedidoRepo := repository.NewPedidoRepository(db)
	estruturaRepo := repository.NewEstruturaProdutoRepository(db)
	estoqueRepo := repository.NewEstoqueRepository(db)
	ordemRepo := repository.NewOrdemProducaoRepository(db)

	return &Necessidade{
		Controller: controller.NewNecessidadeController(
			usecase.NewCalcularNecessidades(pedidoRepo, estruturaRepo, estoqueRepo, ordemRepo),
		),
	}
}
