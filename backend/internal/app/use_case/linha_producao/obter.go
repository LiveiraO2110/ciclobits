package usecase

import "ciclobits/internal/app/persistence/repository"

// ObterLinha busca uma linha de produção pelo código (GET /linhas-producao/{codigo}).
type ObterLinha struct {
	repo *repository.LinhaProducaoRepository
}

func NewObterLinha(
	repo *repository.LinhaProducaoRepository,
) *ObterLinha {
	return &ObterLinha{repo: repo}
}
