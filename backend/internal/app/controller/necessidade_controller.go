package controller

import usecase "ciclobits/internal/app/use_case/necessidade"

type NecessidadeController struct {
	calcular *usecase.CalcularNecessidades
}

func NewNecessidadeController(
	calcular *usecase.CalcularNecessidades,
) *NecessidadeController {
	return &NecessidadeController{calcular: calcular}
}
