package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"errors"

	"gorm.io/gorm"
)

type BuscarPorCodigo struct {
	repo *repository.ProdutoRepository
}

func NewBuscarPorCodigo(repo *repository.ProdutoRepository) *BuscarPorCodigo {
	return &BuscarPorCodigo{repo: repo}
}

func (b *BuscarPorCodigo) Buscar(codigo string) (
	entity.ProdutoEntity,
	error,
) {
	if codigo == "" {
		return entity.ProdutoEntity{}, errors.New("Codigo do produto é obrigatório")
	}

	produto, err := b.repo.BuscarPorCodigo(codigo)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.ProdutoEntity{}, errors.New("Nenhum produco encontrado.")
	}

	if err != nil {
		return entity.ProdutoEntity{}, errors.New("Error ao buscar produto: " + err.Error())
	}

	return mapper.ToProdutoEntity(produto), err
}
