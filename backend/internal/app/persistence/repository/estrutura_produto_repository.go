package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type EstruturaProdutoRepository struct {
	db *gorm.DB
}

func NewEstruturaProdutoRepository(db *gorm.DB) *EstruturaProdutoRepository {
	return &EstruturaProdutoRepository{db: db}
}

func (r *EstruturaProdutoRepository) BuscarEstruturaPorCodigo(codigo string) (
	model.EstruturaProduto,
	error,
) {
	var estrutura model.EstruturaProduto

	err := r.db.
		Preload("Componentes", func(db *gorm.DB) *gorm.DB {
			return db.Order("material_codigo ASC")
		}).
		Where("produto_codigo = ?", codigo).
		First(&estrutura).Error

	if err != nil {
		return model.EstruturaProduto{}, err
	}

	return estrutura, err
}
