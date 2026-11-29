package controller

import usecase "ciclobits/internal/app/use_case/linha_producao"

type LinhaProducaoController struct {
	listar *usecase.ListarLinhas
	obter  *usecase.ObterLinha
}

func NewLinhaProducaoController(
	listar *usecase.ListarLinhas,
	obter *usecase.ObterLinha,
) *LinhaProducaoController {
	return &LinhaProducaoController{listar: listar, obter: obter}
}
