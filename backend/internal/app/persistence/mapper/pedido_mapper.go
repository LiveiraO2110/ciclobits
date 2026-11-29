package mapper

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToPedidoModel(e entity.PedidoEntity) model.Pedido {
	return model.Pedido{
		Numero:        e.Numero,
		Cliente:       e.Cliente,
		ProdutoCodigo: e.Produto.Codigo,
		Quantidade:    e.Quantidade,
		DataPedido:    e.DataPedido,
		DataEntrega:   e.DataEntrega,
		Prioridade:    e.Prioridade,
		Status:        e.Status,
	}
}

func ToPedidoEntity(m model.Pedido) entity.PedidoEntity {
	return entity.PedidoEntity{
		Numero:      m.Numero,
		Cliente:     m.Cliente,
		Produto:     produtoEntityDaFK(m.ProdutoCodigo, m.Produto),
		Quantidade:  m.Quantidade,
		DataPedido:  m.DataPedido,
		DataEntrega: m.DataEntrega,
		Prioridade:  m.Prioridade,
		Status:      m.Status,
	}
}
