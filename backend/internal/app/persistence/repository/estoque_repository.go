package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type EstoqueRepository struct {
	db *gorm.DB
}

func NewEstoqueRepository(db *gorm.DB) *EstoqueRepository {
	return &EstoqueRepository{db: db}
}

func (r *EstoqueRepository) BuscarEstoqueMaterial(codigo_material string) (
	[]model.Estoque,
	error,
) {
	estoque := make([]model.Estoque, 0)

	err := r.db.
		Preload("Material", func(db *gorm.DB) *gorm.DB {
			return db.Order("codigo ASC")
		}).
		Where("material_codigo = ?", codigo_material).
		Find(&estoque).Error

	return estoque, err
}

func (r *EstoqueRepository) BuscarEstoqueProduto(codigo_produto string) (
	[]model.Estoque,
	error,
) {
	estoque := make([]model.Estoque, 0)

	err := r.db.
		Joins("JOIN materiais ON materiais.codigo = estoques.material_codigo").
		Preload("Material", func(db *gorm.DB) *gorm.DB {
			return db.Order("codigo ASC")
		}).
		Where("materiais.codigo_produto = ?", codigo_produto).
		Find(&estoque).Error

	return estoque, err
}
