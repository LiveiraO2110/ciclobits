package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
)

// recursoRepositorio é a interface mínima (lado consumidor) usada pelos use cases de recurso.
type recursoRepositorio interface {
	Listar(filtro repository.FiltroRecursos) ([]model.Recurso, error)
}
