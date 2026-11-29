package usecase

import "ciclobits/internal/app/persistence/repository"

// CalcularNecessidades calcula as necessidades de materiais dos pedidos, reservando primeiro para o prazo mais próximo, sem alterar dados (POST /necessidades/calcular).
type CalcularNecessidades struct {
	pedidoRepo    *repository.PedidoRepository
	estruturaRepo *repository.EstruturaProdutoRepository
	estoqueRepo   *repository.EstoqueRepository
	ordemRepo     *repository.OrdemProducaoRepository
}

func NewCalcularNecessidades(
	pedidoRepo *repository.PedidoRepository,
	estruturaRepo *repository.EstruturaProdutoRepository,
	estoqueRepo *repository.EstoqueRepository,
	ordemRepo *repository.OrdemProducaoRepository,
) *CalcularNecessidades {
	return &CalcularNecessidades{pedidoRepo: pedidoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo, ordemRepo: ordemRepo}
}
