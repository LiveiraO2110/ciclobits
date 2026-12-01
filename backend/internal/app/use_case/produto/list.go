package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
)

type ListarProdutos struct {
	repo produtoListador
}

func NewListarProdutos(repo produtoListador) *ListarProdutos {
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
