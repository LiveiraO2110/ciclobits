package usecase

import "ciclobits/internal/app/persistence/repository"

// RegistrarApontamento registra um apontamento de produção em uma ordem (POST /ordens-producao/{numero}/apontamentos).
type RegistrarApontamento struct {
	repo      *repository.ApontamentoRepository
	ordemRepo *repository.OrdemProducaoRepository
}

func NewRegistrarApontamento(
	repo *repository.ApontamentoRepository,
	ordemRepo *repository.OrdemProducaoRepository,
) *RegistrarApontamento {
	return &RegistrarApontamento{repo: repo, ordemRepo: ordemRepo}
}
