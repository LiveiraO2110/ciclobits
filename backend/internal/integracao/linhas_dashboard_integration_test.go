package integracao

import (
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
)

var camposLinhaDetalhe = []string{
	"codigo", "nome", "responsavel", "capacidade_un_dia", "ordens_ativas",
	"unidades_restantes", "carga_dias", "etapas", "ordens",
}

func TestIntegracaoLinhas_Listar(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/linhas-producao").exigirStatus(http.StatusOK)
	for _, obj := range r.lista() {
		exigirChaves(t, "linha", obj, camposLinhaDetalhe...)
	}

	var linhas []linhaDetalheResp
	r.decodificar(&linhas)
	if len(linhas) != 3 {
		t.Fatalf("esperava 3 linhas, obtive %d", len(linhas))
	}

	type esperado struct {
		codigo, nome, responsavel string
		capacidade                float64
		ativas, restantes, carga  int
		recursos, ordens          []string
	}
	esperados := []esperado{
		// L1: 12 + 30 + 60 = 102 un ÷ 8/dia = 12,75 → 13 dias.
		{"L1", "Linha 1 — Convencionais", "Marcos Lima", 8, 3, 102, 13,
			[]string{"R01", "R02", "R03", "R04"}, []string{"OP-0001", "OP-0002", "OP-0003", "OP-0008", "OP-0009"}},
		// L2: 8 + 20 = 28 un ÷ 3/dia → 10 dias.
		{"L2", "Linha 2 — Profissionais", "Juliana Rocha", 3, 2, 28, 10,
			[]string{"R05", "R06", "R07", "R08"}, []string{"OP-0004", "OP-0005"}},
		// L3: 15 un ÷ 2/dia → 8 dias (OP-0007 concluída não conta).
		{"L3", "Linha 3 — Triciclos", "Paulo Becker", 2, 1, 15, 8,
			[]string{"R09", "R10", "R11", "R12"}, []string{"OP-0006", "OP-0007"}},
	}
	for i, e := range esperados {
		l := linhas[i]
		igual(t, "codigo", l.Codigo, e.codigo)
		igual(t, e.codigo+" nome", l.Nome, e.nome)
		igual(t, e.codigo+" responsavel", l.Responsavel, e.responsavel)
		igual(t, e.codigo+" capacidade_un_dia", l.CapacidadeUnDia, e.capacidade)
		igual(t, e.codigo+" ordens_ativas", l.OrdensAtivas, e.ativas)
		igual(t, e.codigo+" unidades_restantes", l.UnidadesRestantes, e.restantes)
		igual(t, e.codigo+" carga_dias", l.CargaDias, e.carga)
		var recursos []string
		for j, etapa := range l.Etapas {
			igual(t, e.codigo+" etapa sequencia", etapa.Sequencia, j+1)
			if etapa.Descricao == "" {
				t.Errorf("%s etapa %s sem descrição", e.codigo, etapa.Recurso)
			}
			recursos = append(recursos, etapa.Recurso)
		}
		igualSlice(t, e.codigo+" etapas", recursos, e.recursos)
		igualSlice(t, e.codigo+" ordens", numeros(l.Ordens), e.ordens)
	}
	igual(t, "L1 etapa 1", linhas[0].Etapas[0].Descricao, "Corte e preparação de quadros")
	// As ordens da linha trazem os campos calculados.
	igual(t, "OP-0004 atrasada na L2", linhas[1].Ordens[0].Atrasada, true)
}

func TestIntegracaoLinhas_Obter(t *testing.T) {
	a := novoAmbiente(t)

	r := a.get("/linhas-producao/L2").exigirStatus(http.StatusOK)
	exigirChaves(t, "L2", r.objeto(), camposLinhaDetalhe...)
	var l linhaDetalheResp
	r.decodificar(&l)
	igual(t, "codigo", l.Codigo, "L2")
	igual(t, "carga_dias", l.CargaDias, 10)
	igualSlice(t, "ordens", numeros(l.Ordens), []string{"OP-0004", "OP-0005"})
	ptrIgual(t, "aviso OP-0005", l.Ordens[1].AvisoMaterial, ptr("Falta material - Garfo com suspensão MTB (6 un)"))

	t.Run("linha sem recursos nem ordens", func(t *testing.T) {
		if err := a.db.Create(&model.LinhaProducao{Codigo: "L4", Nome: "Linha 4", Responsavel: "Ana", CapacidadeUnDia: 5}).Error; err != nil {
			t.Fatal(err)
		}
		r := a.get("/linhas-producao/L4").exigirStatus(http.StatusOK)
		obj := r.objeto()
		if etapas, ok := obj["etapas"].([]any); !ok || len(etapas) != 0 {
			t.Errorf("etapas deve ser [], obtido %v", obj["etapas"])
		}
		if ordens, ok := obj["ordens"].([]any); !ok || len(ordens) != 0 {
			t.Errorf("ordens deve ser [], obtido %v", obj["ordens"])
		}
		var l linhaDetalheResp
		r.decodificar(&l)
		igual(t, "carga_dias", l.CargaDias, 0)
		igual(t, "ordens_ativas", l.OrdensAtivas, 0)
	})

	t.Run("não encontrada", func(t *testing.T) {
		a.get("/linhas-producao/L9").exigirErro(http.StatusNotFound, "LINHA_NAO_ENCONTRADA")
	})
}

func TestIntegracaoDashboard(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/dashboard").exigirStatus(http.StatusOK)

	obj := r.objeto()
	exigirChaves(t, "dashboard", obj, "data_referencia", "kpis", "alertas", "carga_linhas")
	exigirChaves(t, "kpis", obj["kpis"].(map[string]any),
		"pedidos_pendentes", "unidades_a_produzir", "ordens_em_andamento", "ordens_ativas",
		"percentual_produzido", "ordens_atrasadas", "ordens_fora_do_prazo", "materiais_em_falta", "pedidos_afetados")
	for _, al := range obj["alertas"].([]any) {
		exigirChaves(t, "alerta", al.(map[string]any), "tipo", "mensagem", "detalhe", "referencia")
	}
	for _, c := range obj["carga_linhas"].([]any) {
		exigirChaves(t, "carga_linhas", c.(map[string]any), "linha", "nome", "carga_dias", "ordens_ativas", "capacidade_un_dia")
	}

	var d dashboardResp
	r.decodificar(&d)
	igual(t, "data_referencia", d.DataReferencia, dataReferenciaSeed)

	k := d.Kpis
	igual(t, "pedidos_pendentes", k.PedidosPendentes, 7)
	// 12 (PED-1001) + 8 (PED-1002) + 15 + 20 + 30 + 60 + 8 = 153.
	igual(t, "unidades_a_produzir", k.UnidadesAProduzir, 153)
	igual(t, "ordens_em_andamento", k.OrdensEmAndamento, 2)
	igual(t, "ordens_ativas", k.OrdensAtivas, 6)
	// 32 produzidas de 177 planejadas nas ordens ativas = 18%.
	igual(t, "percentual_produzido", k.PercentualProduzido, 18)
	igual(t, "ordens_atrasadas", k.OrdensAtrasadas, 1)
	igual(t, "ordens_fora_do_prazo", k.OrdensForaDoPrazo, 1)
	igual(t, "materiais_em_falta", k.MateriaisEmFalta, 3)
	igual(t, "pedidos_afetados", k.PedidosAfetados, 3)

	type alerta struct{ tipo, mensagem, detalhe, referencia string }
	var obtidos []alerta
	for _, al := range d.Alertas {
		obtidos = append(obtidos, alerta{al.Tipo, al.Mensagem, al.Detalhe, al.Referencia})
	}
	igualSlice(t, "alertas", obtidos, []alerta{
		{"ordem_atrasada", "OP-0004 está atrasada", "Conclusão prevista era 2026-11-09 · faltam 8 un de Speed Pro Carbon", "OP-0004"},
		{"ordem_fora_do_prazo", "OP-0006 termina depois do prazo do pedido", "Fim previsto 2026-12-08 · entrega do PED-1003 em 2026-12-05 (3 dia(s) depois)", "OP-0006"},
		{"falta_material", "PED-1004 tem falta de material", "Garfo com suspensão MTB (6 un)", "PED-1004"},
		{"falta_material", "PED-1007 tem falta de material", "Quadro carbono speed (6 un)", "PED-1007"},
		{"falta_material", "PED-1006 tem falta de material", "Roda aro 26 (19 un)", "PED-1006"},
		{"pedido_sem_ordem", "PED-1007 não tem ordem de produção", "8 un de Speed Pro Carbon · entrega em 2026-12-12", "PED-1007"},
	})

	type carga struct {
		linha, nome     string
		dias, ativas    int
		capacidadeUnDia float64
	}
	var cargas []carga
	for _, c := range d.CargaLinhas {
		cargas = append(cargas, carga{c.Linha, c.Nome, c.CargaDias, c.OrdensAtivas, c.CapacidadeUnDia})
	}
	igualSlice(t, "carga_linhas", cargas, []carga{
		{"L1", "Linha 1 — Convencionais", 13, 3, 8},
		{"L2", "Linha 2 — Profissionais", 10, 2, 3},
		{"L3", "Linha 3 — Triciclos", 8, 1, 2},
	})
}

func TestIntegracaoDashboard_UsaDataDeReferencia(t *testing.T) {
	a := novoAmbienteNaData(t, "2026-11-15")
	var d dashboardResp
	a.get("/dashboard").exigirStatus(http.StatusOK).decodificar(&d)
	igual(t, "data_referencia", d.DataReferencia, "2026-11-15")
	// OP-0001 (fim 11-12) passa a contar como atrasada junto com a OP-0004.
	igual(t, "ordens_atrasadas", d.Kpis.OrdensAtrasadas, 2)
}

func TestIntegracaoDashboard_RefleteEscritas(t *testing.T) {
	a := novoAmbiente(t)
	// Criar ordem para o PED-1007 remove o alerta pedido_sem_ordem.
	a.post("/ordens-producao", map[string]any{
		"produto": "P003", "pedido": "PED-1007", "quantidade_planejada": 8, "linha": "L2",
		"prioridade": "alta", "data_inicio_prevista": "2026-12-01", "data_fim_prevista": "2026-12-10",
	}).exigirStatus(http.StatusCreated)

	var d dashboardResp
	a.get("/dashboard").exigirStatus(http.StatusOK).decodificar(&d)
	for _, al := range d.Alertas {
		if al.Tipo == "pedido_sem_ordem" {
			t.Errorf("alerta pedido_sem_ordem não deveria existir: %+v", al)
		}
	}
	igual(t, "ordens_ativas", d.Kpis.OrdensAtivas, 7)
	igual(t, "L2 carga_dias (36 un ÷ 3)", d.CargaLinhas[1].CargaDias, 12)
}
