package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

// materiaisListador é a interface (lado consumidor) do use case usado pelo controller.
type materiaisListador interface {
	Listar(filtro repository.FiltroMateriais) ([]entity.MaterialEntity, error)
}

type MaterialController struct {
	listar materiaisListador
}

func NewMaterialController(
	listar materiaisListador,
) *MaterialController {
	return &MaterialController{listar: listar}
}

// Listar atende GET /materiais?tipo=.
func (mc *MaterialController) Listar(c *gin.Context) {
	materiais, err := mc.listar.Listar(repository.FiltroMateriais{Tipo: c.Query("tipo")})
	if err != nil {
		responderErro(c, err)
		return
	}

	materiaisDTO := []dto.MaterialDTO{}

	for _, entity := range materiais {
		materiaisDTO = append(materiaisDTO, mapper.ToMaterialDTO(entity))
	}

	c.JSON(http.StatusOK, materiaisDTO)
}
