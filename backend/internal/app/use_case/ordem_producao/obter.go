package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
)

// ObterOrdem busca uma ordem de produção pelo número (GET /ordens-producao/{numero}).
type ObterOrdem struct {
	repo    *repository.OrdemProducaoRepository
	cenario *regras.CarregadorCenario
}

func NewObterOrdem(
	repo *repository.OrdemProducaoRepository,
	cenario *regras.CarregadorCenario,
) *ObterOrdem {
	return &ObterOrdem{repo: repo, cenario: cenario}
}

func (o *ObterOrdem) Obter(numero string) (entity.OrdemProducaoEntity, error) {
	if _, err := buscarOrdem(o.repo, numero); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	return ordemCalculada(o.cenario, numero)
}
