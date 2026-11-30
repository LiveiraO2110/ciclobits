package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/repository"
	"errors"
)

// SimularProducao calcula o material necessário para uma quantidade e compara com o saldo livre, sem alterar dados (POST /produtos/{codigo}/simulacao).
type SimularProducao struct {
	produtoRepo   *repository.ProdutoRepository
	estruturaRepo *repository.EstruturaProdutoRepository
	estoqueRepo   *repository.EstoqueRepository
}

func NewSimularProducao(
	produtoRepo *repository.ProdutoRepository,
	estruturaRepo *repository.EstruturaProdutoRepository,
	estoqueRepo *repository.EstoqueRepository,
) *SimularProducao {
	return &SimularProducao{produtoRepo: produtoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo}
}

func (s *SimularProducao) Simular(
	codigo_produto string,
	quantidade int,
) (
	entity.ProdutoEntity,
	error,
) {
	estoque, err := s.estoqueRepo.BuscarEstoqueProduto(codigo_produto)

	if len(estoque) == 0 {
		return entity.ProdutoEntity{}, errors.New("Erro ao buscar estoque do produto")
	}

	return entity.ProdutoEntity{}, err
}
