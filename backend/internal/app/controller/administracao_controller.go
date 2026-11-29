package controller

import usecase "ciclobits/internal/app/use_case/administracao"

type AdministracaoController struct {
	restaurar_dados *usecase.RestaurarDados
}

func NewAdministracaoController(
	restaurar_dados *usecase.RestaurarDados,
) *AdministracaoController {
	return &AdministracaoController{restaurar_dados: restaurar_dados}
}
