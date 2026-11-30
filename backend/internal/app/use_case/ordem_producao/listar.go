package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
)

// ListarOrdens lista as ordens de produção, ordenadas por linha e sequência (GET /ordens-producao).
type ListarOrdens struct {
	repo    *repository.OrdemProducaoRepository
	cenario *regras.CarregadorCenario
}

func NewListarOrdens(
	repo *repository.OrdemProducaoRepository,
	cenario *regras.CarregadorCenario,
) *ListarOrdens {
	return &ListarOrdens{repo: repo, cenario: cenario}
}

func (l *ListarOrdens) Listar(filtro repository.FiltroOrdens) ([]entity.OrdemProducaoEntity, error) {
	for _, s := range filtro.Status {
		if !regras.StatusOrdemValido(s) {
			return nil, erro.RequisicaoInvalida("STATUS_INVALIDO", "Status de ordem inválido: "+s+".",
				erro.Detalhe{Campo: "status", Mensagem: "use planejada, liberada, em_producao, concluida ou cancelada"})
		}
	}

	ordensModel, err := l.repo.Listar(filtro)
	if err != nil {
		return nil, err
	}
	cen, err := l.cenario.Carregar()
	if err != nil {
		return nil, err
	}

	ordens := make([]entity.OrdemProducaoEntity, 0, len(ordensModel))
	for _, m := range ordensModel {
		if o, ok := cen.Ordem(m.Numero); ok {
			ordens = append(ordens, o)
		}
	}
	return ordens, nil
}
