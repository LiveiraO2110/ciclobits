package usecase

import "ciclobits/internal/app/persistence/repository"

// ObterPedido busca um pedido pelo número (GET /pedidos/{numero}).
type ObterPedido struct {
	repo *repository.PedidoRepository
}

func NewObterPedido(
	repo *repository.PedidoRepository,
) *ObterPedido {
	return &ObterPedido{repo: repo}
}
