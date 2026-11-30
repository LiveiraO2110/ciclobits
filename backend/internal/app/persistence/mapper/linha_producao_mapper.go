package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToLinhaProducaoModel(l entity.LinhaProducaoEntity) model.LinhaProducao {
	return model.LinhaProducao{
		Codigo:          l.Codigo,
		Nome:            l.Nome,
		Responsavel:     l.Responsavel,
		CapacidadeUnDia: l.CapacidadeUnDia,
	}
}

func ToLinhaProducaoEntity(m model.LinhaProducao) entity.LinhaProducaoEntity {
	return entity.LinhaProducaoEntity{
		Codigo:          m.Codigo,
		Nome:            m.Nome,
		Responsavel:     m.Responsavel,
		CapacidadeUnDia: m.CapacidadeUnDia,
	}
}

// linhaEntityOpcional monta a entidade a partir da FK; usa os dados completos
// só se a associação foi carregada com Preload.
func linhaEntityOpcional(codigo *string, m *model.LinhaProducao) *entity.LinhaProducaoEntity {
	if codigo == nil {
		return nil
	}
	if m != nil && m.Codigo != "" {
		e := ToLinhaProducaoEntity(*m)
		return &e
	}
	return &entity.LinhaProducaoEntity{Codigo: *codigo}
}

func linhaCodigoOpcional(l *entity.LinhaProducaoEntity) *string {
	if l == nil {
		return nil
	}
	codigo := l.Codigo
	return &codigo
}

func ToLinhaProducaoDTO(l entity.LinhaProducaoEntity) dto.LinhaProducaoDTO {
	return dto.LinhaProducaoDTO{
		Codigo:          l.Codigo,
		Nome:            l.Nome,
		Responsavel:     l.Responsavel,
		CapacidadeUnDia: l.CapacidadeUnDia,
	}
}

func ToLinhaDetalheDTO(l entity.LinhaDetalheEntity) dto.LinhaDetalheDTO {
	d := dto.LinhaDetalheDTO{
		Codigo:            l.Linha.Codigo,
		Nome:              l.Linha.Nome,
		Responsavel:       l.Linha.Responsavel,
		CapacidadeUnDia:   l.Linha.CapacidadeUnDia,
		OrdensAtivas:      l.OrdensAtivas,
		UnidadesRestantes: l.UnidadesRestantes,
		CargaDias:         l.CargaDias,
		Etapas:            make([]dto.EtapaLinhaDTO, 0, len(l.Etapas)),
		Ordens:            make([]dto.OrdemProducaoDTO, 0, len(l.Ordens)),
	}
	for _, e := range l.Etapas {
		d.Etapas = append(d.Etapas, dto.EtapaLinhaDTO{
			Sequencia: e.Sequencia,
			Recurso:   e.Recurso.Codigo,
			Descricao: e.Recurso.Descricao,
		})
	}
	for _, o := range l.Ordens {
		d.Ordens = append(d.Ordens, ToOrdemProducaoDTO(o))
	}
	return d
}
