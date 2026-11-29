package repository

import "gorm.io/gorm"

type OrdemProducaoRepository struct {
	db *gorm.DB
}

func NewOrdemProducaoRepository(db *gorm.DB) *OrdemProducaoRepository {
	return &OrdemProducaoRepository{db: db}
}
