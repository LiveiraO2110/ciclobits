package usecase

import "ciclobits/internal/app/persistence/repository"

// ObterOrdem busca uma ordem de produção pelo número (GET /ordens-producao/{numero}).
type ObterOrdem struct {
	repo *repository.OrdemProducaoRepository
}

func NewObterOrdem(
	repo *repository.OrdemProducaoRepository,
) *ObterOrdem {
	return &ObterOrdem{repo: repo}
}
