package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
)

// ListarApontamentos lista os apontamentos de uma ordem, do mais antigo ao mais recente (GET /ordens-producao/{numero}/apontamentos).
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

func (l *ListarApontamentos) Listar(numero string) ([]entity.ApontamentoEntity, error) {
	if _, err := buscarOrdem(l.ordemRepo, numero); err != nil {
		return nil, err
	}

	apontamentosModel, err := l.repo.ListarPorOrdem(numero)
	if err != nil {
		return nil, err
	}

	apontamentos := make([]entity.ApontamentoEntity, 0, len(apontamentosModel))
	for _, m := range apontamentosModel {
		apontamentos = append(apontamentos, mapper.ToApontamentoEntity(m))
	}
	return apontamentos, nil
}
