package usecase

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
)

// Interfaces mínimas (lado consumidor) das dependências do dashboard.

type linhaListador interface {
	Listar() ([]model.LinhaProducao, error)
}

type carregadorCenario interface {
	Carregar() (*regras.Cenario, error)
}
