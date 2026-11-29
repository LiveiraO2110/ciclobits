package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/material"

	"gorm.io/gorm"
)

type Material struct {
	Listar *usecase.ListarMateriais
}

func NewMaterial(db *gorm.DB) *Material {
	repo := repository.NewMaterialRepository(db)

	return &Material{
		Listar: usecase.NewListarMateriais(repo),
	}
}
