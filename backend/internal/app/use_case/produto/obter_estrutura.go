package usecase

import "ciclobits/internal/app/persistence/repository"

// ObterEstruturaProduto retorna a estrutura (BOM) de um produto (GET /produtos/{codigo}/estrutura).
type ObterEstruturaProduto struct {
	produtoRepo   *repository.ProdutoRepository
	estruturaRepo *repository.EstruturaProdutoRepository
}

func NewObterEstruturaProduto(
	produtoRepo *repository.ProdutoRepository,
	estruturaRepo *repository.EstruturaProdutoRepository,
) *ObterEstruturaProduto {
	return &ObterEstruturaProduto{produtoRepo: produtoRepo, estruturaRepo: estruturaRepo}
}
