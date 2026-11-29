package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarOrdens lista as ordens de produção (GET /ordens-producao).
type ListarOrdens struct {
	repo *repository.OrdemProducaoRepository
}

func NewListarOrdens(
	repo *repository.OrdemProducaoRepository,
) *ListarOrdens {
	return &ListarOrdens{repo: repo}
}
