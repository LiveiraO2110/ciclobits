package modules

import (
	"ciclobits/internal/app/controller"
	usecase "ciclobits/internal/app/use_case/administracao"

	"gorm.io/gorm"
)

type Administracao struct {
	Controller *controller.AdministracaoController
}

func NewAdministracao(db *gorm.DB) *Administracao {
	return &Administracao{
		Controller: controller.NewAdministracaoController(
			usecase.NewRestaurarDados(db),
		),
	}
}
