package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/persistence/mapper"
	usecase "ciclobits/internal/app/use_case/material"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MaterialController struct {
	listar *usecase.ListarMateriais
}

func NewMaterialController(
	listar *usecase.ListarMateriais,
) *MaterialController {
	return &MaterialController{listar: listar}
}

func (mc *MaterialController) Listar(c *gin.Context) {
	materiais, err := mc.listar.Listar()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	materiaisDTO := []dto.MaterialDTO{}

	for _, entity := range materiais {
		materiaisDTO = append(materiaisDTO, mapper.ToMaterialDTO(entity))
	}

	c.JSON(http.StatusOK, materiaisDTO)
}
