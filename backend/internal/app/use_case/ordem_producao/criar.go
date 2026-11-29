package usecase

import "ciclobits/internal/app/persistence/repository"

// CriarOrdem cria uma ordem de produção (POST /ordens-producao).
type CriarOrdem struct {
	repo        *repository.OrdemProducaoRepository
	pedidoRepo  *repository.PedidoRepository
	produtoRepo *repository.ProdutoRepository
	linhaRepo   *repository.LinhaProducaoRepository
}

func NewCriarOrdem(
	repo *repository.OrdemProducaoRepository,
	pedidoRepo *repository.PedidoRepository,
	produtoRepo *repository.ProdutoRepository,
	linhaRepo *repository.LinhaProducaoRepository,
) *CriarOrdem {
	return &CriarOrdem{repo: repo, pedidoRepo: pedidoRepo, produtoRepo: produtoRepo, linhaRepo: linhaRepo}
}
