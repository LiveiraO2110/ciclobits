package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/produto"

	"gorm.io/gorm"
)

type EstruturaProduto struct {
	ObterEstrutura *usecase.ObterEstruturaProduto
}

func NewEstruturaProduto(db *gorm.DB) *EstruturaProduto {
	produtoRepo := repository.NewProdutoRepository(db)
	repo := repository.NewEstruturaProdutoRepository(db)

	return &EstruturaProduto{
		ObterEstrutura: usecase.NewObterEstruturaProduto(produtoRepo, repo),
	}
}
