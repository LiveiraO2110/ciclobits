package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/estoque"

	"gorm.io/gorm"
)

type Estoque struct {
	Controller *controller.EstoqueController
}

func NewEstoque(db *gorm.DB) *Estoque {
	repo := repository.NewEstoqueRepository(db)
	materialRepo := repository.NewMaterialRepository(db)

	return &Estoque{
		Controller: controller.NewEstoqueController(
			usecase.NewListarEstoque(repo),
			usecase.NewRegistrarEntradaEstoque(repo, materialRepo),
		),
	}
}
