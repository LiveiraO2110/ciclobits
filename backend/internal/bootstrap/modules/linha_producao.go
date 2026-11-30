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
	recursoRepo := repository.NewRecursoRepository(db)
	cenario := novoCarregadorCenario(db)

	return &LinhaProducao{
		Controller: controller.NewLinhaProducaoController(
			usecase.NewListarLinhas(repo, recursoRepo, cenario),
			usecase.NewObterLinha(repo, recursoRepo, cenario),
		),
	}
}
