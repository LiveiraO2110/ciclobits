package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
)

type ListarProdutos struct {
	repo *repository.ProdutoRepository
}

func NewListarProdutos(repo *repository.ProdutoRepository) *ListarProdutos {
	return &ListarProdutos{repo: repo}
}

func (l *ListarProdutos) Listar() (
	[]entity.ProdutoEntity, error,
) {
	produtos := []entity.ProdutoEntity{}

	produtosModel, err := l.repo.Listar()

	if err != nil {
		return []entity.ProdutoEntity{}, err
	}

	for _, model := range produtosModel {
		produtos = append(produtos, mapper.ToProdutoEntity(model))
	}

	return produtos, err
}
