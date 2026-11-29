package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarLinhas lista as linhas de produção (GET /linhas-producao).
type ListarLinhas struct {
	repo *repository.LinhaProducaoRepository
}

func NewListarLinhas(
	repo *repository.LinhaProducaoRepository,
) *ListarLinhas {
	return &ListarLinhas{repo: repo}
}
