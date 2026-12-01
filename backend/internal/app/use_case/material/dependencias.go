package usecase

import "ciclobits/internal/app/persistence/model"

// materialRepositorio é a interface mínima (lado consumidor) usada pelos use cases de material.
type materialRepositorio interface {
	Listar() ([]model.Material, error)
}
