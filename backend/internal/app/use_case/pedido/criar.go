package usecase

import "ciclobits/internal/app/persistence/repository"

// CriarPedido cria um novo pedido (POST /pedidos).
type CriarPedido struct {
	repo        *repository.PedidoRepository
	produtoRepo *repository.ProdutoRepository
}

func NewCriarPedido(
	repo *repository.PedidoRepository,
	produtoRepo *repository.ProdutoRepository,
) *CriarPedido {
	return &CriarPedido{repo: repo, produtoRepo: produtoRepo}
}
