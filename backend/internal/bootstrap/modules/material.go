package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/material"

	"gorm.io/gorm"
)

type Material struct {
	Controller *controller.MaterialController
}

func NewMaterial(db *gorm.DB) *Material {
	repo := repository.NewMaterialRepository(db)

	return &Material{
		Controller: controller.NewMaterialController(
			usecase.NewListarMateriais(repo),
		),
	}
}
