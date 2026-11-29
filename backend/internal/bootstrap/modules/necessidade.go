package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/necessidade"

	"gorm.io/gorm"
)

type Necessidade struct {
	Calcular *usecase.CalcularNecessidades
}

func NewNecessidade(db *gorm.DB) *Necessidade {
	pedidoRepo := repository.NewPedidoRepository(db)
	estruturaRepo := repository.NewEstruturaProdutoRepository(db)
	estoqueRepo := repository.NewEstoqueRepository(db)
	ordemRepo := repository.NewOrdemProducaoRepository(db)

	return &Necessidade{
		Calcular: usecase.NewCalcularNecessidades(pedidoRepo, estruturaRepo, estoqueRepo, ordemRepo),
	}
}
