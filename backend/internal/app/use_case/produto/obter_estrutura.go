package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"errors"

	"gorm.io/gorm"
)

// ObterEstruturaProduto retorna a estrutura (BOM) de um produto (GET /produtos/{codigo}/estrutura).
type ObterEstruturaProduto struct {
	estruturaRepo *repository.EstruturaProdutoRepository
}

func NewObterEstruturaProduto(
	estruturaRepo *repository.EstruturaProdutoRepository,
) *ObterEstruturaProduto {
	return &ObterEstruturaProduto{estruturaRepo: estruturaRepo}
}

func (s *ObterEstruturaProduto) ObterEstrturaProduto(codigo string) (
	entity.EstruturaProdutoEntity,
	error,
) {

	if codigo == "" {
		return entity.EstruturaProdutoEntity{}, errors.New("Códgio inválido")
	}

	estrutura, err := s.estruturaRepo.BuscarEstruturaPorCodigo(codigo)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.EstruturaProdutoEntity{}, errors.New("Estrutura não encontrada")
	}

	if err != nil {
		return entity.EstruturaProdutoEntity{}, errors.New("Erro ao buscar estrutura")
	}

	return mapper.ToEstruturaProdutoEntity(estrutura), err
}
