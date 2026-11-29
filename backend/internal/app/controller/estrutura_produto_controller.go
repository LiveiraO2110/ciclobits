package controller

import usecase "ciclobits/internal/app/use_case/produto"

type EstruturaProdutoController struct {
	obter_estrutura *usecase.ObterEstruturaProduto
}

func NewEstruturaProdutoController(
	obter_estrutura *usecase.ObterEstruturaProduto,
) *EstruturaProdutoController {
	return &EstruturaProdutoController{obter_estrutura: obter_estrutura}
}
