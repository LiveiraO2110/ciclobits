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

// Listar retorna o estoque de todos os materiais.
func (r *EstoqueRepository) Listar() (
	[]model.Estoque,
	error,
) {
	estoque := make([]model.Estoque, 0)

	err := r.db.
		Preload("Material").
		Order("material_codigo ASC").
		Find(&estoque).Error

	return estoque, err
}

// BuscarPorMateriais retorna o estoque dos materiais informados.
func (r *EstoqueRepository) BuscarPorMateriais(codigos []string) (
	[]model.Estoque,
	error,
) {
	estoque := make([]model.Estoque, 0)

	err := r.db.
		Preload("Material").
		Where("material_codigo IN ?", codigos).
		Find(&estoque).Error

	return estoque, err
}
