package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoteiroEtapa struct {
	ID               uuid.UUID
	ProdutoCodigo    string
	Produto          Produto
	Sequencia        int
	RecursoCodigo    string
	Recurso          Recurso
	TempoUnitarioMin float64 `gorm:"check:chk_roteiro_tempo,tempo_unitario_min > 0"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}
