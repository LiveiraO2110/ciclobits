package usecase

import "ciclobits/internal/app/persistence/model"

// Interfaces mínimas (lado consumidor) das dependências dos use cases de produto.
// Os repositórios concretos as satisfazem; nos testes são substituídas por mocks.

type produtoListador interface {
	Listar() ([]model.Produto, error)
}

type produtoBuscador interface {
	BuscarPorCodigo(codigo string) (model.Produto, error)
}

type estruturaBuscador interface {
	BuscarEstruturaPorCodigo(codigo string) (model.EstruturaProduto, error)
}

type estoqueBuscador interface {
	BuscarPorMateriais(codigos []string) ([]model.Estoque, error)
}
