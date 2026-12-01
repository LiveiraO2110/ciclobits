package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
)

// Interfaces mínimas (lado consumidor) das dependências dos use cases de pedido.
// Os repositórios concretos as satisfazem; nos testes são substituídas por mocks.

type pedidoRepositorio interface {
	ExisteNumero(numero string) (bool, error)
	ProximoNumero() (string, error)
	Criar(pedido model.Pedido) error
}

type produtoBuscador interface {
	BuscarPorCodigo(codigo string) (model.Produto, error)
}

type carregadorCenario interface {
	Carregar() (*regras.Cenario, error)
}
