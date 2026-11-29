package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarApontamentos lista os apontamentos de uma ordem (GET /ordens-producao/{numero}/apontamentos).
type ListarApontamentos struct {
	repo      *repository.ApontamentoRepository
	ordemRepo *repository.OrdemProducaoRepository
}

func NewListarApontamentos(
	repo *repository.ApontamentoRepository,
	ordemRepo *repository.OrdemProducaoRepository,
) *ListarApontamentos {
	return &ListarApontamentos{repo: repo, ordemRepo: ordemRepo}
}
