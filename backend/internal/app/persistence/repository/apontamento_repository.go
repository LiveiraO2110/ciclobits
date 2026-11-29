package repository

import "gorm.io/gorm"

type ApontamentoRepository struct {
	db *gorm.DB
}

func NewApontamentoRepository(db *gorm.DB) *ApontamentoRepository {
	return &ApontamentoRepository{db: db}
}
