package modules

import (
	usecase "ciclobits/internal/app/use_case/administracao"

	"gorm.io/gorm"
)

type Administracao struct {
	RestaurarDados *usecase.RestaurarDados
}

func NewAdministracao(db *gorm.DB) *Administracao {
	return &Administracao{
		RestaurarDados: usecase.NewRestaurarDados(db),
	}
}
