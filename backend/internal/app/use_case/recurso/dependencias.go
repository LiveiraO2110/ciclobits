package usecase

import "ciclobits/internal/app/persistence/model"

// recursoRepositorio é a interface mínima (lado consumidor) usada pelos use cases de recurso.
type recursoRepositorio interface {
	Listar() ([]model.Recurso, error)
}
