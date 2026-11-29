package controller

import usecase "ciclobits/internal/app/use_case/estoque"

type EstoqueController struct {
	listar            *usecase.ListarEstoque
	registrar_entrada *usecase.RegistrarEntradaEstoque
}

func NewEstoqueController(
	listar *usecase.ListarEstoque,
	registrar_entrada *usecase.RegistrarEntradaEstoque,
) *EstoqueController {
	return &EstoqueController{listar: listar, registrar_entrada: registrar_entrada}
}
