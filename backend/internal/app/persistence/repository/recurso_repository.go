package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type RecursoRepository struct {
	db *gorm.DB
}

func NewRecursoRepository(db *gorm.DB) *RecursoRepository {
	return &RecursoRepository{db: db}
}

// ListarPorLinha retorna os recursos da linha ordenados por código (ordem das etapas).
func (r *RecursoRepository) ListarPorLinha(linha string) ([]model.Recurso, error) {
	var recursos []model.Recurso
	err := r.db.
		Where("linha_codigo = ?", linha).
		Order("codigo ASC").
		Find(&recursos).Error
	return recursos, err
}

func (r *RecursoRepository) Listar() (
	[]model.Recurso,
	error,
) {
	var recursos []model.Recurso

	err := r.db.Find(&recursos).Error

	return recursos, err
}
