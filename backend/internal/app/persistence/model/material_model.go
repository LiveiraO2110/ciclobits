package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	TipoMateriaPrima = "materia_prima"
	TipoComponente   = "componente"
	TipoEmbalagem    = "embalagem"
)

type Material struct {
	Codigo             string `gorm:"primaryKey;size:4;check:chk_material_codigo,codigo GLOB 'M[0-9][0-9][0-9]'" json:"codigo"`
	Descricao          string
	Tipo               string
	UnidadeMedida      string
	PrazoReposicaoDias *int16 `gorm:"check:chk_material_prazo,prazo_reposicao_dias >= 0"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt `gorm:"index"`
}
