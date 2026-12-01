package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
)

// ListarRecursos lista os recursos (GET /recursos?linha=). Sem recursos, devolve lista vazia.
type ListarRecursos struct {
	repo recursoRepositorio
}

func NewListarRecursos(
	repo recursoRepositorio,
) *ListarRecursos {
	return &ListarRecursos{repo: repo}
}

func (l *ListarRecursos) Listar(filtro repository.FiltroRecursos) (
	[]entity.RecursoEntity,
	error,
) {
	recursosModel, err := l.repo.Listar(filtro)
	if err != nil {
		return nil, err
	}

	recursos := make([]entity.RecursoEntity, 0, len(recursosModel))
	for _, model := range recursosModel {
		recursos = append(recursos, mapper.ToRecursoEntity(model))
	}
	return recursos, nil
}
