package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
)

// ListarLinhas lista as linhas de produção com carga, etapas e ordens (GET /linhas-producao).
type ListarLinhas struct {
	repo        *repository.LinhaProducaoRepository
	recursoRepo *repository.RecursoRepository
	cenario     *regras.CarregadorCenario
}

func NewListarLinhas(
	repo *repository.LinhaProducaoRepository,
	recursoRepo *repository.RecursoRepository,
	cenario *regras.CarregadorCenario,
) *ListarLinhas {
	return &ListarLinhas{repo: repo, recursoRepo: recursoRepo, cenario: cenario}
}

func (l *ListarLinhas) Listar() ([]entity.LinhaDetalheEntity, error) {
	linhasModel, err := l.repo.Listar()
	if err != nil {
		return nil, err
	}
	cen, err := l.cenario.Carregar()
	if err != nil {
		return nil, err
	}

	linhas := make([]entity.LinhaDetalheEntity, 0, len(linhasModel))
	for _, m := range linhasModel {
		detalhe, err := montarDetalhe(mapper.ToLinhaProducaoEntity(m), l.recursoRepo, cen)
		if err != nil {
			return nil, err
		}
		linhas = append(linhas, detalhe)
	}
	return linhas, nil
}

func montarDetalhe(
	linha entity.LinhaProducaoEntity,
	recursoRepo *repository.RecursoRepository,
	cen *regras.Cenario,
) (entity.LinhaDetalheEntity, error) {
	recursosModel, err := recursoRepo.ListarPorLinha(linha.Codigo)
	if err != nil {
		return entity.LinhaDetalheEntity{}, err
	}
	recursos := make([]entity.RecursoEntity, 0, len(recursosModel))
	for _, r := range recursosModel {
		recursos = append(recursos, mapper.ToRecursoEntity(r))
	}
	return regras.MontarLinhaDetalhe(linha, recursos, cen), nil
}
