package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/linha_producao"

	"gorm.io/gorm"
)

type LinhaProducao struct {
	Listar *usecase.ListarLinhas
	Obter  *usecase.ObterLinha
}

func NewLinhaProducao(db *gorm.DB) *LinhaProducao {
	repo := repository.NewLinhaProducaoRepository(db)

	return &LinhaProducao{
		Listar: usecase.NewListarLinhas(repo),
		Obter:  usecase.NewObterLinha(repo),
	}
}
