package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type MaterialRepository struct {
	db *gorm.DB
}

func NewMaterialRepository(db *gorm.DB) *MaterialRepository {
	return &MaterialRepository{db: db}
}

// FiltroMateriais são os filtros opcionais de GET /materiais (?tipo=).
type FiltroMateriais struct {
	Tipo string
}

func (r *MaterialRepository) Listar(filtro FiltroMateriais) (
	[]model.Material,
	error,
) {
	var materiais []model.Material

	consulta := r.db
	if filtro.Tipo != "" {
		consulta = consulta.Where("tipo = ?", filtro.Tipo)
	}

	err := consulta.Order("codigo ASC").Find(&materiais).Error

	return materiais, err
}
