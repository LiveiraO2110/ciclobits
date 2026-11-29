package repository

import "gorm.io/gorm"

type EstruturaProdutoRepository struct {
	db *gorm.DB
}

func NewEstruturaProdutoRepository(db *gorm.DB) *EstruturaProdutoRepository {
	return &EstruturaProdutoRepository{db: db}
}
