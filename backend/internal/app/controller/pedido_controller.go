package controller

import usecase "ciclobits/internal/app/use_case/pedido"

type PedidoController struct {
	listar *usecase.ListarPedidos
	criar  *usecase.CriarPedido
	obter  *usecase.ObterPedido
}

func NewPedidoController(
	listar *usecase.ListarPedidos,
	criar *usecase.CriarPedido,
	obter *usecase.ObterPedido,
) *PedidoController {
	return &PedidoController{listar: listar, criar: criar, obter: obter}
}
