package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
)

// materialRepositorio é a interface mínima (lado consumidor) usada pelos use cases de material.
type materialRepositorio interface {
	Listar(filtro repository.FiltroMateriais) ([]model.Material, error)
}
