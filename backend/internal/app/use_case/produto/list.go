package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
)

// ListarProdutos lista os produtos (GET /produtos?ativo=&linha=).
type ListarProdutos struct {
	repo produtoListador
}

func NewListarProdutos(repo produtoListador) *ListarProdutos {
	return &ListarProdutos{repo: repo}
}

func (l *ListarProdutos) Listar(filtro repository.FiltroProdutos) (
	[]entity.ProdutoEntity, error,
) {
	produtosModel, err := l.repo.Listar(filtro)
	if err != nil {
		return nil, err
	}

	produtos := make([]entity.ProdutoEntity, 0, len(produtosModel))
	for _, model := range produtosModel {
		produtos = append(produtos, mapper.ToProdutoEntity(model))
	}
	return produtos, nil
}
