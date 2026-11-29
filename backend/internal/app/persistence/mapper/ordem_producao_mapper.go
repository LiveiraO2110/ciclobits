package mapper

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToOrdemProducaoModel(e entity.OrdemProducaoEntity) model.OrdemProducao {
	m := model.OrdemProducao{
		Numero:               e.Numero,
		LinhaCodigo:          e.LinhaProducao.Codigo,
		ProdutoCodigo:        e.Produto.Codigo,
		Prioridade:           e.Prioridade,
		SequenciaProgramacao: e.SequenciaProgramacao,
		QuantidadePlanejada:  e.QuantidadePlanejada,
		QuantidadeProduzida:  e.QuantidadeProduzida,
		QuantidadeRefugada:   e.QuantidadeRefugada,
		DataEmissao:          e.DataEmissao,
		DataInicioPrevista:   e.DataInicioPrevista,
		DataFimPrevista:      e.DataFimPrevista,
		DataConclusao:        e.DataConclusao,
		Status:               e.Status,
		Observacao:           e.Observacao,
	}
	if e.Pedido != nil {
		numero := e.Pedido.Numero
		m.PedidoNumero = &numero
	}
	return m
}

func ToOrdemProducaoEntity(m model.OrdemProducao) entity.OrdemProducaoEntity {
	linha := entity.LinhaProducaoEntity{Codigo: m.LinhaCodigo}
	if m.LinhaProducao.Codigo != "" {
		linha = ToLinhaProducaoEntity(m.LinhaProducao)
	}

	e := entity.OrdemProducaoEntity{
		Numero:               m.Numero,
		LinhaProducao:        linha,
		Produto:              produtoEntityDaFK(m.ProdutoCodigo, m.Produto),
		Prioridade:           m.Prioridade,
		SequenciaProgramacao: m.SequenciaProgramacao,
		QuantidadePlanejada:  m.QuantidadePlanejada,
		QuantidadeProduzida:  m.QuantidadeProduzida,
		QuantidadeRefugada:   m.QuantidadeRefugada,
		DataEmissao:          m.DataEmissao,
		DataInicioPrevista:   m.DataInicioPrevista,
		DataFimPrevista:      m.DataFimPrevista,
		DataConclusao:        m.DataConclusao,
		Status:               m.Status,
		Observacao:           m.Observacao,
	}

	if m.PedidoNumero != nil {
		if m.Pedido != nil && m.Pedido.Numero != "" {
			p := ToPedidoEntity(*m.Pedido)
			e.Pedido = &p
		} else {
			e.Pedido = &entity.PedidoEntity{Numero: *m.PedidoNumero}
		}
	}
	return e
}
