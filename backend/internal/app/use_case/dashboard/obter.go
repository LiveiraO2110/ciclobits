package usecase

import "ciclobits/internal/app/persistence/repository"

// ObterDashboard monta a visão geral do PCP: KPIs, alertas e carga das linhas (GET /dashboard).
type ObterDashboard struct {
	pedidoRepo  *repository.PedidoRepository
	ordemRepo   *repository.OrdemProducaoRepository
	estoqueRepo *repository.EstoqueRepository
	linhaRepo   *repository.LinhaProducaoRepository
}

func NewObterDashboard(
	pedidoRepo *repository.PedidoRepository,
	ordemRepo *repository.OrdemProducaoRepository,
	estoqueRepo *repository.EstoqueRepository,
	linhaRepo *repository.LinhaProducaoRepository,
) *ObterDashboard {
	return &ObterDashboard{pedidoRepo: pedidoRepo, ordemRepo: ordemRepo, estoqueRepo: estoqueRepo, linhaRepo: linhaRepo}
}
