package usecase

import "ciclobits/internal/app/entity"

// ObterPedido busca um pedido pelo número (GET /pedidos/{numero}).
type ObterPedido struct {
	cenario carregadorCenario
}

func NewObterPedido(
	cenario carregadorCenario,
) *ObterPedido {
	return &ObterPedido{cenario: cenario}
}

func (o *ObterPedido) Obter(numero string) (entity.PedidoDetalheEntity, error) {
	cen, err := o.cenario.Carregar()
	if err != nil {
		return entity.PedidoDetalheEntity{}, err
	}
	return pedidoDoCenario(cen, numero)
}
