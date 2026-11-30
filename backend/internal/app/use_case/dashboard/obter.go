package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"fmt"
)

// ObterDashboard monta a visão geral do PCP: KPIs, alertas e carga das linhas (GET /dashboard).
type ObterDashboard struct {
	linhaRepo *repository.LinhaProducaoRepository
	cenario   *regras.CarregadorCenario
}

func NewObterDashboard(
	linhaRepo *repository.LinhaProducaoRepository,
	cenario *regras.CarregadorCenario,
) *ObterDashboard {
	return &ObterDashboard{linhaRepo: linhaRepo, cenario: cenario}
}

const layoutData = "2006-01-02"

func (d *ObterDashboard) Obter() (entity.DashboardEntity, error) {
	cen, err := d.cenario.Carregar()
	if err != nil {
		return entity.DashboardEntity{}, err
	}
	linhasModel, err := d.linhaRepo.Listar()
	if err != nil {
		return entity.DashboardEntity{}, err
	}

	dash := entity.DashboardEntity{
		DataReferencia: cen.Referencia,
		Alertas:        make([]entity.AlertaDashboardEntity, 0),
	}

	// --- Ordens --- //
	var planejado, produzido int
	var foraDoPrazo []entity.AlertaDashboardEntity
	pedidosComOrdemAberta := map[string]bool{}

	for _, o := range cen.Ordens {
		if !regras.OrdemAberta(o.Status) {
			continue
		}
		dash.Kpis.OrdensAtivas++
		planejado += int(o.QuantidadePlanejada)
		produzido += int(o.QuantidadeProduzida)
		if o.Status == model.OrdemProducaoEmProducao {
			dash.Kpis.OrdensEmAndamento++
		}
		if o.Pedido != nil {
			pedidosComOrdemAberta[o.Pedido.Numero] = true
		}

		if o.Atrasada {
			dash.Kpis.OrdensAtrasadas++
			dash.Alertas = append(dash.Alertas, entity.AlertaDashboardEntity{
				Tipo:     entity.AlertaOrdemAtrasada,
				Mensagem: o.Numero + " está atrasada",
				Detalhe: fmt.Sprintf("Conclusão prevista era %s · faltam %s de %s",
					o.DataFimPrevista.Format(layoutData),
					regras.FormatarQuantidade(float64(regras.QuantidadeRestante(o)), o.Produto.UnidadeMedida),
					o.Produto.Descricao),
				Referencia: o.Numero,
			})
		}

		if o.DiasDeFolga != nil && *o.DiasDeFolga < 0 {
			dash.Kpis.OrdensForaDoPrazo++
			foraDoPrazo = append(foraDoPrazo, entity.AlertaDashboardEntity{
				Tipo:     entity.AlertaOrdemForaDoPrazo,
				Mensagem: o.Numero + " termina depois do prazo do pedido",
				Detalhe: fmt.Sprintf("Fim previsto %s · entrega do %s em %s (%d dia(s) depois)",
					o.DataFimPrevista.Format(layoutData),
					o.Pedido.Numero,
					o.Pedido.DataEntrega.Format(layoutData),
					-*o.DiasDeFolga),
				Referencia: o.Numero,
			})
		}
	}
	if planejado > 0 {
		dash.Kpis.PercentualProduzido = min(produzido*100/planejado, 100)
	}
	dash.Alertas = append(dash.Alertas, foraDoPrazo...)

	// --- Pedidos e materiais --- //
	materiaisEmFalta := map[string]bool{}
	var semOrdem []entity.AlertaDashboardEntity

	for _, p := range cen.Pedidos {
		if !regras.PedidoAberto(p) {
			continue
		}
		dash.Kpis.PedidosPendentes++
		aProduzir := cen.QuantidadeAProduzir(p)
		dash.Kpis.UnidadesAProduzir += aProduzir

		if faltas := cen.FaltasDoPedido(p.Numero); len(faltas) > 0 {
			dash.Kpis.PedidosAfetados++
			for _, f := range faltas {
				materiaisEmFalta[f.Material.Codigo] = true
			}
			dash.Alertas = append(dash.Alertas, entity.AlertaDashboardEntity{
				Tipo:       entity.AlertaFaltaMaterial,
				Mensagem:   p.Numero + " tem falta de material",
				Detalhe:    regras.DescreverFaltas(faltas),
				Referencia: p.Numero,
			})
		}

		if aProduzir > 0 && !pedidosComOrdemAberta[p.Numero] {
			semOrdem = append(semOrdem, entity.AlertaDashboardEntity{
				Tipo:     entity.AlertaPedidoSemOrdem,
				Mensagem: p.Numero + " não tem ordem de produção",
				Detalhe: fmt.Sprintf("%s de %s · entrega em %s",
					regras.FormatarQuantidade(float64(aProduzir), p.Produto.UnidadeMedida),
					p.Produto.Descricao,
					p.DataEntrega.Format(layoutData)),
				Referencia: p.Numero,
			})
		}
	}
	// Ordens para estoque (sem pedido) também podem consumir material em falta.
	for _, o := range cen.Ordens {
		if o.Pedido == nil {
			for _, f := range cen.FaltasDaOrdem(o) {
				materiaisEmFalta[f.Material.Codigo] = true
			}
		}
	}
	dash.Kpis.MateriaisEmFalta = len(materiaisEmFalta)
	dash.Alertas = append(dash.Alertas, semOrdem...)

	// --- Carga das linhas --- //
	for _, m := range linhasModel {
		dash.CargaLinhas = append(dash.CargaLinhas, regras.MontarLinhaDetalhe(mapper.ToLinhaProducaoEntity(m), nil, cen))
	}

	return dash, nil
}
