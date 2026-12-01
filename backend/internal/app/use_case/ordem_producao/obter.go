package usecase

import (
	"ciclobits/internal/app/entity"
)

// ObterOrdem busca uma ordem de produção pelo número (GET /ordens-producao/{numero}).
type ObterOrdem struct {
	repo    ordemRepositorio
	cenario carregadorCenario
}

func NewObterOrdem(
	repo ordemRepositorio,
	cenario carregadorCenario,
) *ObterOrdem {
	return &ObterOrdem{repo: repo, cenario: cenario}
}

func (o *ObterOrdem) Obter(numero string) (entity.OrdemProducaoEntity, error) {
	if _, err := buscarOrdem(o.repo, numero); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	return ordemCalculada(o.cenario, numero)
}
