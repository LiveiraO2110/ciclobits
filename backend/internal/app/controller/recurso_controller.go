package controller

import usecase "ciclobits/internal/app/use_case/recurso"

type RecursoController struct {
	listar *usecase.ListarRecursos
}

func NewRecursoController(
	listar *usecase.ListarRecursos,
) *RecursoController {
	return &RecursoController{listar: listar}
}
