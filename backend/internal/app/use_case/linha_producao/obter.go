package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"errors"

	"gorm.io/gorm"
)

// ObterLinha busca uma linha de produção pelo código, com carga, etapas e ordens (GET /linhas-producao/{codigo}).
type ObterLinha struct {
	repo        *repository.LinhaProducaoRepository
	recursoRepo *repository.RecursoRepository
	cenario     *regras.CarregadorCenario
}

func NewObterLinha(
	repo *repository.LinhaProducaoRepository,
	recursoRepo *repository.RecursoRepository,
	cenario *regras.CarregadorCenario,
) *ObterLinha {
	return &ObterLinha{repo: repo, recursoRepo: recursoRepo, cenario: cenario}
}

func (o *ObterLinha) Obter(codigo string) (entity.LinhaDetalheEntity, error) {
	linhaModel, err := o.repo.BuscarPorCodigo(codigo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.LinhaDetalheEntity{}, erro.NaoEncontrado("LINHA_NAO_ENCONTRADA", "Linha de produção "+codigo+" não encontrada.")
	}
	if err != nil {
		return entity.LinhaDetalheEntity{}, err
	}

	cen, err := o.cenario.Carregar()
	if err != nil {
		return entity.LinhaDetalheEntity{}, err
	}
	return montarDetalhe(mapper.ToLinhaProducaoEntity(linhaModel), o.recursoRepo, cen)
}
