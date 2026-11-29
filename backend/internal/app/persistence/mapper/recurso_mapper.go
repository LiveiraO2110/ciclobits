package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToRecursoModel(r entity.RecursoEntity) model.Recurso {
	return model.Recurso{
		Codigo:             r.Codigo,
		Descricao:          r.Descricao,
		Tipo:               r.Tipo,
		CapacidadeHorasDia: r.CapacidadeHorasDia,
		Status:             r.Status,
		LinhaCodigo:        linhaCodigoOpcional(r.LinhaProducao),
	}
}

func ToRecursoEntity(m model.Recurso) entity.RecursoEntity {
	return entity.RecursoEntity{
		Codigo:             m.Codigo,
		Descricao:          m.Descricao,
		Tipo:               m.Tipo,
		CapacidadeHorasDia: m.CapacidadeHorasDia,
		Status:             m.Status,
		LinhaProducao:      linhaEntityOpcional(m.LinhaCodigo, m.LinhaProducao),
	}
}

func ToRecursoDTO(r entity.RecursoEntity) dto.RecursoDTO {
	return dto.RecursoDTO{
		Codigo:             r.Codigo,
		Descricao:          r.Descricao,
		Tipo:               r.Tipo,
		CapacidadeHorasDia: r.CapacidadeHorasDia,
		Status:             r.Status,
		Linha:              linhaCodigoOpcional(r.LinhaProducao),
	}
}
