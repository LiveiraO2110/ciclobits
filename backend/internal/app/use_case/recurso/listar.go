package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"errors"
)

// ListarRecursos lista os recursos (GET /recursos).
type ListarRecursos struct {
	repo recursoRepositorio
}

func NewListarRecursos(
	repo recursoRepositorio,
) *ListarRecursos {
	return &ListarRecursos{repo: repo}
}

func (l *ListarRecursos) Listar() (
	[]entity.RecursoEntity,
	error,
) {
	recurso, err := l.repo.Listar()

	var recursosEntity []entity.RecursoEntity

	if err != nil {
		return []entity.RecursoEntity{}, errors.New("Error ao buscar recursos: " + err.Error())
	}

	if len(recurso) == 0 {
		return []entity.RecursoEntity{}, errors.New("Nenhum recurso encontrado")
	}

	for _, model := range recurso {
		recursosEntity = append(recursosEntity, mapper.ToRecursoEntity(model))
	}

	return recursosEntity, err
}
