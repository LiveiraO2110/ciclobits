package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type LinhaProducaoRepository struct {
	db *gorm.DB
}

func NewLinhaProducaoRepository(db *gorm.DB) *LinhaProducaoRepository {
	return &LinhaProducaoRepository{db: db}
}

func (r *LinhaProducaoRepository) Listar() ([]model.LinhaProducao, error) {
	var linhas []model.LinhaProducao
	err := r.db.Order("codigo ASC").Find(&linhas).Error
	return linhas, err
}

func (r *LinhaProducaoRepository) BuscarPorCodigo(codigo string) (model.LinhaProducao, error) {
	var linha model.LinhaProducao
	err := r.db.Where("codigo = ?", codigo).First(&linha).Error
	return linha, err
}
