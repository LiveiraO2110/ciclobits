package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
)

// Interfaces mínimas (lado consumidor) das dependências dos use cases de linha de produção.

type linhaRepositorio interface {
	Listar() ([]model.LinhaProducao, error)
	BuscarPorCodigo(codigo string) (model.LinhaProducao, error)
}

type recursoPorLinha interface {
	ListarPorLinha(linha string) ([]model.Recurso, error)
}

type carregadorCenario interface {
	Carregar() (*regras.Cenario, error)
}
