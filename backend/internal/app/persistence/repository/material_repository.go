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

func (r *MaterialRepository) Listar() (
	[]model.Material,
	error,
) {
	var materiais []model.Material

	err := r.db.
		Find(&materiais).Error

	return materiais, err
}
