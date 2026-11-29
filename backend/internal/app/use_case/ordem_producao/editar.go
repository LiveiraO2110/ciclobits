package usecase

import "ciclobits/internal/app/persistence/repository"

// EditarOrdem edita uma ordem de produção (PATCH /ordens-producao/{numero}).
type EditarOrdem struct {
	repo      *repository.OrdemProducaoRepository
	linhaRepo *repository.LinhaProducaoRepository
}

func NewEditarOrdem(
	repo *repository.OrdemProducaoRepository,
	linhaRepo *repository.LinhaProducaoRepository,
) *EditarOrdem {
	return &EditarOrdem{repo: repo, linhaRepo: linhaRepo}
}
