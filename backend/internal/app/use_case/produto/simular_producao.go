package usecase

import "ciclobits/internal/app/persistence/repository"

// SimularProducao calcula o material necessário para uma quantidade e compara com o saldo livre, sem alterar dados (POST /produtos/{codigo}/simulacao).
type SimularProducao struct {
	produtoRepo   *repository.ProdutoRepository
	estruturaRepo *repository.EstruturaProdutoRepository
	estoqueRepo   *repository.EstoqueRepository
}

func NewSimularProducao(
	produtoRepo *repository.ProdutoRepository,
	estruturaRepo *repository.EstruturaProdutoRepository,
	estoqueRepo *repository.EstoqueRepository,
) *SimularProducao {
	return &SimularProducao{produtoRepo: produtoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo}
}
