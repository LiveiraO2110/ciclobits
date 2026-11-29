package repository

import "gorm.io/gorm"

type EstoqueRepository struct {
	db *gorm.DB
}

func NewEstoqueRepository(db *gorm.DB) *EstoqueRepository {
	return &EstoqueRepository{db: db}
}
