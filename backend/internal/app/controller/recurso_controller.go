package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

// recursosListador é a interface (lado consumidor) do use case usado pelo controller.
type recursosListador interface {
	Listar(filtro repository.FiltroRecursos) ([]entity.RecursoEntity, error)
}

type RecursoController struct {
	listar recursosListador
}

func NewRecursoController(
	listar recursosListador,
) *RecursoController {
	return &RecursoController{listar: listar}
}

// Listar atende GET /recursos?linha=.
func (rc *RecursoController) Listar(c *gin.Context) {
	recursos, err := rc.listar.Listar(repository.FiltroRecursos{Linha: c.Query("linha")})
	if err != nil {
		responderErro(c, err)
		return
	}

	var recursosDTO = []dto.RecursoDTO{}

	for _, entity := range recursos {
		recursosDTO = append(recursosDTO, mapper.ToRecursoDTO(entity))
	}

	c.JSON(http.StatusOK, recursosDTO)
}
