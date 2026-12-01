package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
)

// Interfaces mínimas (lado consumidor) das dependências dos use cases de produto.
// Os repositórios concretos as satisfazem; nos testes são substituídas por mocks.

type produtoListador interface {
	Listar(filtro repository.FiltroProdutos) ([]model.Produto, error)
}

type produtoBuscador interface {
	BuscarPorCodigo(codigo string) (model.Produto, error)
}

type estruturaBuscador interface {
	BuscarEstruturaPorCodigo(codigo string) (model.EstruturaProduto, error)
}

// estruturaRepositorio também lista todas as estruturas (para tambem_usado_em).
type estruturaRepositorio interface {
	estruturaBuscador
	Listar() ([]model.EstruturaProduto, error)
}

type estoqueBuscador interface {
	BuscarPorMateriais(codigos []string) ([]model.Estoque, error)
}
