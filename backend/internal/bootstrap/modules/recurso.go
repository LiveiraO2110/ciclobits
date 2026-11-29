package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/recurso"

	"gorm.io/gorm"
)

type Recurso struct {
	Listar *usecase.ListarRecursos
}

func NewRecurso(db *gorm.DB) *Recurso {
	repo := repository.NewRecursoRepository(db)

	return &Recurso{
		Listar: usecase.NewListarRecursos(repo),
	}
}
