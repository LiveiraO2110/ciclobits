package controller

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/testutil"
)

type mockNecessidades struct {
	resultado entity.NecessidadesEntity
	err       error
	chamado   bool
	numeros   []string
}

func (m *mockNecessidades) Calcular(numeros []string) (entity.NecessidadesEntity, error) {
	m.chamado, m.numeros = true, numeros
	return m.resultado, m.err
}

func necessidadesExemplo() entity.NecessidadesEntity {
	quadro := entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro alumínio", UnidadeMedida: "UN"}
	return entity.NecessidadesEntity{
		Resumo: entity.ResumoNecessidadesEntity{ItensCalculados: 1, ItensEmFalta: 1, PedidosAtendiveis: 0, PedidosTotal: 1},
		Pedidos: []entity.PedidoNecessidadeEntity{{
			Pedido: entity.PedidoEntity{
				Numero: "PV-001", Cliente: "Loja A", Produto: entity.ProdutoEntity{Codigo: "P001"},
				DataEntrega: testutil.Data("2026-11-20"),
			},
			QuantidadeAProduzir: 5,
			Situacao:            entity.SituacaoPedidoFaltaMaterial,
			MateriaisEmFalta:    []entity.MaterialEmFaltaEntity{{Material: quadro, Falta: 2.5}},
		}},
		Materiais: []entity.MaterialNecessarioEntity{{
			Material: quadro, Necessario: 10, SaldoLivre: 7.5, Saldo: -2.5, Situacao: entity.SituacaoFalta,
		}},
	}
}

func calcularNecessidades(t *testing.T, m *mockNecessidades, corpo string) map[string]any {
	t.Helper()
	w := executar(t, http.MethodPost, "/necessidades/calcular", "/necessidades/calcular", corpo, NewNecessidadeController(m).Calcular)
	exigirStatus(t, w, http.StatusOK)
	return objeto(t, w)
}

func TestNecessidadesCalcular(t *testing.T) {
	m := &mockNecessidades{resultado: necessidadesExemplo()}
	r := calcularNecessidades(t, m, `{"pedidos": ["PV-001", "PV-002"]}`)

	if !reflect.DeepEqual(m.numeros, []string{"PV-001", "PV-002"}) {
		t.Fatalf("números repassados = %v", m.numeros)
	}
	exigirChaves(t, r, "resumo", "pedidos", "materiais")

	resumo := r["resumo"].(map[string]any)
	exigirChaves(t, resumo, "itens_calculados", "itens_em_falta", "pedidos_atendiveis", "pedidos_total")
	esperadoResumo := map[string]any{"itens_calculados": 1.0, "itens_em_falta": 1.0, "pedidos_atendiveis": 0.0, "pedidos_total": 1.0}
	if !reflect.DeepEqual(resumo, esperadoResumo) {
		t.Errorf("resumo = %v, esperado %v", resumo, esperadoResumo)
	}

	pedido := r["pedidos"].([]any)[0].(map[string]any)
	exigirChaves(t, pedido, "numero", "cliente", "produto", "quantidade_a_produzir", "data_entrega", "situacao", "materiais_em_falta")
	esperadoPedido := map[string]any{
		"numero": "PV-001", "cliente": "Loja A", "produto": "P001", "quantidade_a_produzir": 5.0,
		"data_entrega": "2026-11-20", "situacao": "falta_material",
		"materiais_em_falta": []any{map[string]any{"material": "M001", "falta": 2.5}},
	}
	if !reflect.DeepEqual(pedido, esperadoPedido) {
		t.Errorf("pedido = %v, esperado %v", pedido, esperadoPedido)
	}

	material := r["materiais"].([]any)[0].(map[string]any)
	esperadoMaterial := map[string]any{
		"codigo": "M001", "descricao": "Quadro alumínio", "unidade_medida": "UN",
		"necessario": 10.0, "saldo_livre": 7.5, "saldo": -2.5, "situacao": "falta",
	}
	if !reflect.DeepEqual(material, esperadoMaterial) {
		t.Errorf("material = %v, esperado %v", material, esperadoMaterial)
	}
}

func TestNecessidadesCalcularSemPedidosInformados(t *testing.T) {
	for _, corpo := range []string{`{}`, `{"pedidos": []}`, `{"pedidos": null}`, ""} {
		m := &mockNecessidades{}
		r := calcularNecessidades(t, m, corpo)
		if !m.chamado || len(m.numeros) != 0 {
			t.Fatalf("corpo %q: esperava chamada sem números, veio %v (chamado=%v)", corpo, m.numeros, m.chamado)
		}
		// Listas vazias serializam como [] (não null).
		if l, ok := r["pedidos"].([]any); !ok || len(l) != 0 {
			t.Errorf("corpo %q: pedidos = %v, esperado []", corpo, r["pedidos"])
		}
		if l, ok := r["materiais"].([]any); !ok || len(l) != 0 {
			t.Errorf("corpo %q: materiais = %v, esperado []", corpo, r["materiais"])
		}
	}
}

func TestNecessidadesCalcularJSONMalformado(t *testing.T) {
	for _, corpo := range []string{`{"pedidos": `, `{"pedidos": "PV-001"}`, `[1, 2]`} {
		m := &mockNecessidades{}
		w := executar(t, http.MethodPost, "/necessidades/calcular", "/necessidades/calcular", corpo, NewNecessidadeController(m).Calcular)
		exigirErroJSON(t, w, http.StatusBadRequest, "JSON_INVALIDO")
		if m.chamado {
			t.Fatalf("corpo %q: use case não deveria ser chamado", corpo)
		}
	}
}

func TestNecessidadesCalcularErros(t *testing.T) {
	casos := []struct {
		err    error
		status int
		codigo string
	}{
		{erro.NaoEncontrado("PEDIDO_NAO_ENCONTRADO", "Pedido PV-999 não encontrado."), http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO"},
		{errors.New("falha no banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		m := &mockNecessidades{err: c.err}
		w := executar(t, http.MethodPost, "/necessidades/calcular", "/necessidades/calcular", `{"pedidos": ["PV-999"]}`, NewNecessidadeController(m).Calcular)
		exigirErroJSON(t, w, c.status, c.codigo)
	}
}
