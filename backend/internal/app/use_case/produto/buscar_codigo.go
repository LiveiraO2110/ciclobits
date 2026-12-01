package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"errors"

	"gorm.io/gorm"
)

// BuscarPorCodigo obtém um produto com o roteiro (GET /produtos/{codigo}).
type BuscarPorCodigo struct {
	repo produtoBuscador
}

func NewBuscarPorCodigo(repo produtoBuscador) *BuscarPorCodigo {
	return &BuscarPorCodigo{repo: repo}
}

func (b *BuscarPorCodigo) Buscar(codigo string) (
	entity.ProdutoEntity,
	error,
) {
	if codigo == "" {
		return entity.ProdutoEntity{}, erro.RequisicaoInvalida("CODIGO_OBRIGATORIO", "O código do produto é obrigatório.")
	}

	produto, err := b.repo.BuscarPorCodigo(codigo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.ProdutoEntity{}, produtoNaoEncontrado(codigo)
	}
	if err != nil {
		return entity.ProdutoEntity{}, err
	}

	return mapper.ToProdutoEntity(produto), nil
}

func produtoNaoEncontrado(codigo string) error {
	return erro.NaoEncontrado("PRODUTO_NAO_ENCONTRADO", "Produto "+codigo+" não encontrado.")
}
