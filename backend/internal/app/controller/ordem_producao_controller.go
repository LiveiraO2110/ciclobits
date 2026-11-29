package controller

import usecase "ciclobits/internal/app/use_case/ordem_producao"

type OrdemProducaoController struct {
	listar                *usecase.ListarOrdens
	criar                 *usecase.CriarOrdem
	obter                 *usecase.ObterOrdem
	editar                *usecase.EditarOrdem
	listar_apontamentos   *usecase.ListarApontamentos
	registrar_apontamento *usecase.RegistrarApontamento
}

func NewOrdemProducaoController(
	listar *usecase.ListarOrdens,
	criar *usecase.CriarOrdem,
	obter *usecase.ObterOrdem,
	editar *usecase.EditarOrdem,
	listar_apontamentos *usecase.ListarApontamentos,
	registrar_apontamento *usecase.RegistrarApontamento,
) *OrdemProducaoController {
	return &OrdemProducaoController{listar: listar, criar: criar, obter: obter, editar: editar, listar_apontamentos: listar_apontamentos, registrar_apontamento: registrar_apontamento}
}
