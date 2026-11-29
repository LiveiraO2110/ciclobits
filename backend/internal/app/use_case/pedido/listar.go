package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarPedidos lista os pedidos ordenados por data_entrega (GET /pedidos).
type ListarPedidos struct {
	repo *repository.PedidoRepository
}

func NewListarPedidos(
	repo *repository.PedidoRepository,
) *ListarPedidos {
	return &ListarPedidos{repo: repo}
}
