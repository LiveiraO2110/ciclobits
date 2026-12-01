package usecase

import "ciclobits/internal/app/persistence/model"

// Interface mínima (lado consumidor) do repositório usado pelos use cases de estoque.
// O repositório concreto a satisfaz; nos testes é substituída por um fake.
type estoqueRepositorio interface {
	Listar() ([]model.Estoque, error)
	BuscarPorMaterial(codigo string) (model.Estoque, error)
	Salvar(estoque model.Estoque) error
}
