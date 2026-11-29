package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarRecursos lista os recursos (GET /recursos).
type ListarRecursos struct {
	repo *repository.RecursoRepository
}

func NewListarRecursos(
	repo *repository.RecursoRepository,
) *ListarRecursos {
	return &ListarRecursos{repo: repo}
}
