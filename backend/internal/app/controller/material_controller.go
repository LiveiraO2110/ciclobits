package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// materiaisListador é a interface (lado consumidor) do use case usado pelo controller.
type materiaisListador interface {
	Listar() ([]entity.MaterialEntity, error)
}

type MaterialController struct {
	listar materiaisListador
}

func NewMaterialController(
	listar materiaisListador,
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
