package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// recursosListador é a interface (lado consumidor) do use case usado pelo controller.
type recursosListador interface {
	Listar() ([]entity.RecursoEntity, error)
}

type RecursoController struct {
	listar recursosListador
}

func NewRecursoController(
	listar recursosListador,
) *RecursoController {
	return &RecursoController{listar: listar}
}

func (rc *RecursoController) Listar(c *gin.Context) {
	recursos, err := rc.listar.Listar()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	var recursosDTO = []dto.RecursoDTO{}

	for _, entity := range recursos {
		recursosDTO = append(recursosDTO, mapper.ToRecursoDTO(entity))
	}

	c.JSON(http.StatusOK, recursosDTO)
}
