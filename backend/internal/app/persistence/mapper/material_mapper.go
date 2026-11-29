package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToMaterialModel(e entity.MaterialEntity) model.Material {
	return model.Material{
		Codigo:             e.Codigo,
		Descricao:          e.Descricao,
		Tipo:               e.Tipo,
		UnidadeMedida:      e.UnidadeMedida,
		PrazoReposicaoDias: e.PrazoReposicaoDias,
	}
}

func ToMaterialEntity(m model.Material) entity.MaterialEntity {
	return entity.MaterialEntity{
		Codigo:             m.Codigo,
		Descricao:          m.Descricao,
		Tipo:               m.Tipo,
		UnidadeMedida:      m.UnidadeMedida,
		PrazoReposicaoDias: m.PrazoReposicaoDias,
	}
}

func materialEntityDaFK(codigo string, m model.Material) entity.MaterialEntity {
	if m.Codigo != "" {
		return ToMaterialEntity(m)
	}
	return entity.MaterialEntity{Codigo: codigo}
}

func ToMaterialDTO(m entity.MaterialEntity) dto.MaterialDTO {
	return dto.MaterialDTO{
		Codigo:             m.Codigo,
		Descricao:          m.Descricao,
		Tipo:               m.Tipo,
		UnidadeMedida:      m.UnidadeMedida,
		PrazoReposicaoDias: m.PrazoReposicaoDias,
	}
}
