package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
)

func ToSimulacaoDTO(s entity.SimulacaoEntity) dto.SimulacaoDTO {
	d := dto.SimulacaoDTO{
		Produto:          s.Produto.Codigo,
		Quantidade:       s.Quantidade,
		LoteMinimo:       s.Produto.LoteMinimo,
		AbaixoLoteMinimo: s.AbaixoLoteMinimo,
		SemFaltas:        s.SemFaltas,
		Componentes:      make([]dto.ComponenteSimuladoDTO, 0, len(s.Componentes)),
	}
	for _, c := range s.Componentes {
		d.Componentes = append(d.Componentes, dto.ComponenteSimuladoDTO{
			Material:             c.Material.Codigo,
			Descricao:            c.Material.Descricao,
			UnidadeMedida:        c.Material.UnidadeMedida,
			QuantidadePorUnidade: c.QuantidadePorUnidade,
			PerdaPercentual:      c.PerdaPercentual,
			Necessario:           c.Necessario,
			SaldoLivre:           c.SaldoLivre,
			Situacao:             c.Situacao,
		})
	}
	return d
}
