package mapper

import (
	"ciclobits/internal/app/dto"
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

func ToOrdemProducaoDTO(o entity.OrdemProducaoEntity) dto.OrdemProducaoDTO {
	d := dto.OrdemProducaoDTO{
		Numero:               o.Numero,
		Produto:              o.Produto.Codigo,
		ProdutoDescricao:     o.Produto.Descricao,
		Prioridade:           o.Prioridade,
		Linha:                o.LinhaProducao.Codigo,
		SequenciaProgramacao: o.SequenciaProgramacao,
		QuantidadePlanejada:  o.QuantidadePlanejada,
		QuantidadeProduzida:  o.QuantidadeProduzida,
		QuantidadeRefugada:   o.QuantidadeRefugada,
		DataEmissao:          formatarData(o.DataEmissao),
		DataInicioPrevista:   formatarData(o.DataInicioPrevista),
		DataFimPrevista:      formatarData(o.DataFimPrevista),
		DataConclusao:        formatarDataOpcional(o.DataConclusao),
		Status:               o.Status,
		Observacao:           o.Observacao,
		Atrasada:             o.Atrasada,
		DiasDeFolga:          o.DiasDeFolga,
		AvisoMaterial:        o.AvisoMaterial,
	}

	if o.Pedido != nil {
		numero := o.Pedido.Numero
		d.Pedido = &numero
		// Cliente e data de entrega só existem se o pedido foi carregado (Preload).
		if o.Pedido.Cliente != "" {
			cliente := o.Pedido.Cliente
			d.Cliente = &cliente
			d.DataEntregaPedido = formatarDataOpcional(&o.Pedido.DataEntrega)
		}
	}

	if restante := o.QuantidadePlanejada - o.QuantidadeProduzida; restante > 0 {
		d.QuantidadeRestante = restante
	}
	if o.QuantidadePlanejada > 0 {
		d.PercentualProduzido = min(int(o.QuantidadeProduzida)*100/int(o.QuantidadePlanejada), 100)
	}

	return d
}
