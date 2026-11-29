package repository

import "gorm.io/gorm"

type LinhaProducaoRepository struct {
	db *gorm.DB
}

func NewLinhaProducaoRepository(db *gorm.DB) *LinhaProducaoRepository {
	return &LinhaProducaoRepository{db: db}
}
