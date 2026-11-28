package model

import (
	"time"

	"gorm.io/gorm"
)

type LinhaProducao struct {
	Codigo          string `gorm:"primaryKey;size:3;check:chk_linha_codigo,codigo GLOB 'L[0-9]' OR codigo GLOB 'L[0-9][0-9]'" json:"codigo"`
	Nome            string
	Responsavel     string
	CapacidadeUnDia int16 `gorm:"check:chk_linha_capacidade,capacidade_un_dia > 0"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
}
