package mapper

import (
	"ciclobits/internal/app/dto"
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

func ToPedidoDTO(p entity.PedidoEntity) dto.PedidoDTO {
	return dto.PedidoDTO{
		Numero:           p.Numero,
		Cliente:          p.Cliente,
		Produto:          p.Produto.Codigo,
		ProdutoDescricao: p.Produto.Descricao,
		Quantidade:       p.Quantidade,
		DataPedido:       formatarData(p.DataPedido),
		DataEntrega:      formatarData(p.DataEntrega),
		Prioridade:       p.Prioridade,
		Status:           p.Status,
	}
}

func ToPedidoDetalheDTO(p entity.PedidoDetalheEntity) dto.PedidoDetalheDTO {
	ordens := make([]dto.ResumoOrdemDTO, 0, len(p.Ordens))
	for _, o := range p.Ordens {
		ordens = append(ordens, dto.ResumoOrdemDTO{Numero: o.Numero, Status: o.Status, Atrasada: o.Atrasada})
	}
	return dto.PedidoDetalheDTO{
		PedidoDTO:           ToPedidoDTO(p.PedidoEntity),
		QuantidadeProduzida: p.QuantidadeProduzida,
		QuantidadeAProduzir: p.QuantidadeAProduzir,
		DiasParaEntrega:     p.DiasParaEntrega,
		Materiais:           p.Materiais,
		Ordens:              ordens,
	}
}
