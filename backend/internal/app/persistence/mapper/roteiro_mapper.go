package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToRoteiroModel(r entity.RoteiroEntity) model.RoteiroEtapa {
	return model.RoteiroEtapa{
		ID:               r.ID,
		ProdutoCodigo:    r.ProdutoCodigo,
		Sequencia:        r.Sequencia,
		RecursoCodigo:    r.Recurso.Codigo,
		TempoUnitarioMin: r.TempoUnitarioMin,
	}
}

func ToRoteiroEntity(m model.RoteiroEtapa) entity.RoteiroEntity {
	recurso := entity.RecursoEntity{Codigo: m.RecursoCodigo}
	if m.Recurso.Codigo != "" {
		recurso = ToRecursoEntity(m.Recurso)
	}
	return entity.RoteiroEntity{
		ID:               m.ID,
		ProdutoCodigo:    m.ProdutoCodigo,
		Sequencia:        m.Sequencia,
		Recurso:          recurso,
		TempoUnitarioMin: m.TempoUnitarioMin,
	}
}

func ToRoteiroDTO(r entity.RoteiroEntity) dto.RoteiroDTO {
	return dto.RoteiroDTO{
		Sequencia:        int16(r.Sequencia),
		Recurso:          r.Recurso.Codigo,
		TempoUnitarioMin: r.TempoUnitarioMin,
	}
}
