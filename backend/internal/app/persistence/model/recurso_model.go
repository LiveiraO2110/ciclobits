package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	RecursoDisponivel = "disponivel"
	RecursoManutencao = "manutencao"
	RecursoInativo    = "inativo"
)

type Recurso struct {
	Codigo             string `gorm:"primaryKey" json:"codigo"`
	Descricao          string
	Tipo               string
	CapacidadeHorasDia float64 `gorm:"check:chk_recurso_capacidade,capacidade_horas_dia > 0 AND capacidade_horas_dia <= 24"`
	Status             string
	LinhaCodigo        *string
	LinhaProducao      *LinhaProducao `gorm:"foreignKey:LinhaCodigo"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt `gorm:"index"`
}
