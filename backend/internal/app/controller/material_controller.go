package controller

import usecase "ciclobits/internal/app/use_case/material"

type MaterialController struct {
	listar *usecase.ListarMateriais
}

func NewMaterialController(
	listar *usecase.ListarMateriais,
) *MaterialController {
	return &MaterialController{listar: listar}
}
