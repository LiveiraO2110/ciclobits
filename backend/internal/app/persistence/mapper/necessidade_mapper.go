package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
)

// ToNecessidadesDTO converte o resultado do cálculo; listas vazias saem como [] (não null).
func ToNecessidadesDTO(n entity.NecessidadesEntity) dto.NecessidadesDTO {
	d := dto.NecessidadesDTO{
		Resumo: dto.ResumoNecessidadesDTO{
			ItensCalculados:   n.Resumo.ItensCalculados,
			ItensEmFalta:      n.Resumo.ItensEmFalta,
			PedidosAtendiveis: n.Resumo.PedidosAtendiveis,
			PedidosTotal:      n.Resumo.PedidosTotal,
		},
		Pedidos:   make([]dto.PedidoNecessidadeDTO, 0, len(n.Pedidos)),
		Materiais: make([]dto.MaterialNecessarioDTO, 0, len(n.Materiais)),
	}
	for _, p := range n.Pedidos {
		pd := dto.PedidoNecessidadeDTO{
			Numero:              p.Pedido.Numero,
			Cliente:             p.Pedido.Cliente,
			Produto:             p.Pedido.Produto.Codigo,
			QuantidadeAProduzir: p.QuantidadeAProduzir,
			DataEntrega:         formatarData(p.Pedido.DataEntrega),
			Situacao:            p.Situacao,
			MateriaisEmFalta:    make([]dto.MaterialEmFaltaDTO, 0, len(p.MateriaisEmFalta)),
		}
		for _, f := range p.MateriaisEmFalta {
			pd.MateriaisEmFalta = append(pd.MateriaisEmFalta, dto.MaterialEmFaltaDTO{Material: f.Material.Codigo, Falta: f.Falta})
		}
		d.Pedidos = append(d.Pedidos, pd)
	}
	for _, m := range n.Materiais {
		d.Materiais = append(d.Materiais, dto.MaterialNecessarioDTO{
			Codigo:        m.Material.Codigo,
			Descricao:     m.Material.Descricao,
			UnidadeMedida: m.Material.UnidadeMedida,
			Necessario:    m.Necessario,
			SaldoLivre:    m.SaldoLivre,
			Saldo:         m.Saldo,
			Situacao:      m.Situacao,
		})
	}
	return d
}
