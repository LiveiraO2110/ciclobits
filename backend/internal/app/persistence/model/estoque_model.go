package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Estoque struct {
	ID                   uuid.UUID
	MaterialCodigo       string `gorm:"uniqueIndex"`
	Material             Material
	QuantidadeDisponivel float64 `gorm:"check:chk_estoque_disponivel,quantidade_disponivel >= 0"`
	QuantidadeReservada  float64 `gorm:"default:0;check:chk_estoque_reservada,quantidade_reservada >= 0"`
	EstoqueMinimo        float64 `gorm:"check:chk_estoque_minimo,estoque_minimo >= 0"`
	DataAtualizacao      time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            gorm.DeletedAt `gorm:"index"`
}
