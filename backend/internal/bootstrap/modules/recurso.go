package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/recurso"

	"gorm.io/gorm"
)

type Recurso struct {
	Controller *controller.RecursoController
}

func NewRecurso(db *gorm.DB) *Recurso {
	repo := repository.NewRecursoRepository(db)

	return &Recurso{
		Controller: controller.NewRecursoController(
			usecase.NewListarRecursos(repo),
		),
	}
}
