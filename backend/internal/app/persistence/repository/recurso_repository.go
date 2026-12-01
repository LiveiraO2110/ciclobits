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

// FiltroRecursos são os filtros opcionais de GET /recursos (?linha=).
type FiltroRecursos struct {
	Linha string
}

func (r *RecursoRepository) Listar(filtro FiltroRecursos) (
	[]model.Recurso,
	error,
) {
	var recursos []model.Recurso

	consulta := r.db
	if filtro.Linha != "" {
		consulta = consulta.Where("linha_codigo = ?", filtro.Linha)
	}

	err := consulta.Order("codigo ASC").Find(&recursos).Error

	return recursos, err
}
