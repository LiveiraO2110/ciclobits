package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
)

// Interfaces mínimas (lado consumidor) das dependências do cálculo de necessidades.
// Os repositórios concretos as satisfazem; nos testes são substituídas por mocks.

type pedidoListador interface {
	Listar() ([]model.Pedido, error)
}

type estruturaListador interface {
	Listar() ([]model.EstruturaProduto, error)
}

type estoqueListador interface {
	Listar() ([]model.Estoque, error)
}

type ordemListador interface {
	Listar(filtro repository.FiltroOrdens) ([]model.OrdemProducao, error)
}
