package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
)

// Interfaces mínimas (lado consumidor) das dependências dos use cases de ordem de produção.
// Os repositórios concretos as satisfazem; nos testes são substituídas por mocks.

type ordemRepositorio interface {
	Listar(filtro repository.FiltroOrdens) ([]model.OrdemProducao, error)
	BuscarPorNumero(numero string) (model.OrdemProducao, error)
	ExisteNumero(numero string) (bool, error)
	ProximoNumero() (string, error)
	ListarAbertasDaLinha(linha string) ([]model.OrdemProducao, error)
	Criar(ordem model.OrdemProducao) error
	SalvarVarias(ordens []model.OrdemProducao) error
}

type apontamentoRepositorio interface {
	ListarPorOrdem(numero string) ([]model.Apontamento, error)
	RegistrarComOrdens(apontamento model.Apontamento, ordens ...model.OrdemProducao) error
}

type pedidoRepositorio interface {
	BuscarPorNumero(numero string) (model.Pedido, error)
	AtualizarStatus(numero, status string) error
}

type produtoBuscador interface {
	BuscarPorCodigo(codigo string) (model.Produto, error)
}

type linhaBuscador interface {
	BuscarPorCodigo(codigo string) (model.LinhaProducao, error)
}

type carregadorCenario interface {
	Carregar() (*regras.Cenario, error)
}
