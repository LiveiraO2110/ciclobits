package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/persistence/mapper"
	usecase "ciclobits/internal/app/use_case/recurso"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RecursoController struct {
	listar *usecase.ListarRecursos
}

func NewRecursoController(
	listar *usecase.ListarRecursos,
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
