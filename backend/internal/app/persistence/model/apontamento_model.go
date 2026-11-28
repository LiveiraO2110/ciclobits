package model

import (
	"time"

	"gorm.io/gorm"
)

type Apontamento struct {
	ID                  uint `gorm:"primaryKey;autoIncrement"`
	OrdemProducaoNumero string
	OrdemProducao       OrdemProducao
	Data                time.Time
	QuantidadeProduzida int16 `gorm:"check:chk_apontamento_qtd_produzida,quantidade_produzida >= 1"`
	QuantidadeRefugada  int16 `gorm:"default:0;check:chk_apontamento_qtd_refugada,quantidade_refugada >= 0"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           gorm.DeletedAt `gorm:"index"`
}
