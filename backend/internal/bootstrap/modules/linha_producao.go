package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/linha_producao"

	"gorm.io/gorm"
)

type LinhaProducao struct {
	Controller *controller.LinhaProducaoController
}

func NewLinhaProducao(db *gorm.DB) *LinhaProducao {
	repo := repository.NewLinhaProducaoRepository(db)

	return &LinhaProducao{
		Controller: controller.NewLinhaProducaoController(
			usecase.NewListarLinhas(repo),
			usecase.NewObterLinha(repo),
		),
	}
}
