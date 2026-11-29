package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/produto"

	"gorm.io/gorm"
)

type EstruturaProduto struct {
	Controller *controller.EstruturaProdutoController
}

func NewEstruturaProduto(db *gorm.DB) *EstruturaProduto {
	produtoRepo := repository.NewProdutoRepository(db)
	repo := repository.NewEstruturaProdutoRepository(db)

	return &EstruturaProduto{
		Controller: controller.NewEstruturaProdutoController(
			usecase.NewObterEstruturaProduto(produtoRepo, repo),
		),
	}
}
