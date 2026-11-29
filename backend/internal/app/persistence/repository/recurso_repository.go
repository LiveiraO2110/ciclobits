package repository

import "gorm.io/gorm"

type RecursoRepository struct {
	db *gorm.DB
}

func NewRecursoRepository(db *gorm.DB) *RecursoRepository {
	return &RecursoRepository{db: db}
}
