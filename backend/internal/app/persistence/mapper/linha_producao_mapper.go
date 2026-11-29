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
