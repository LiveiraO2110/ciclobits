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

type Componente struct {
	ID                 uuid.UUID
	EstruturaProdutoID uuid.UUID
	MaterialCodigo     string
	Material           Material
	Quantidade         float64  `gorm:"check:chk_componente_quantidade,quantidade > 0"`
	PerdaPercentual    *float64 `gorm:"check:chk_componente_perda,perda_percentual >= 0 AND perda_percentual <= 100"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt `gorm:"index"`
}
