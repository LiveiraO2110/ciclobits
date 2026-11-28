package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EstruturaProduto struct {
	ID            uuid.UUID
	ProdutoCodigo string `gorm:"uniqueIndex"`
	Produto       Produto
	Componentes   []Componente
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
