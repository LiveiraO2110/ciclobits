package integracao

import (
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
)

var camposEstoque = []string{
	"material", "descricao", "quantidade_disponivel", "quantidade_reservada",
	"estoque_minimo", "data_atualizacao", "saldo_livre",
}

type estoqueResp struct {
	Material             string  `json:"material"`
	Descricao            string  `json:"descricao"`
	QuantidadeDisponivel float64 `json:"quantidade_disponivel"`
	QuantidadeReservada  float64 `json:"quantidade_reservada"`
	EstoqueMinimo        float64 `json:"estoque_minimo"`
	DataAtualizacao      string  `json:"data_atualizacao"`
	SaldoLivre           float64 `json:"saldo_livre"`
}

// estoqueDoMaterial busca o item de GET /estoque do material informado.
func (a *ambiente) estoqueDoMaterial(material string) estoqueResp {
	a.t.Helper()
	var itens []estoqueResp
	a.get("/estoque").exigirStatus(http.StatusOK).decodificar(&itens)
	for _, e := range itens {
		if e.Material == material {
			return e
		}
	}
	a.t.Fatalf("material %s ausente de GET /estoque", material)
	return estoqueResp{}
}

// ---------- GET /estoque ----------

func TestIntegracaoEstoque_Listar(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/estoque").exigirStatus(http.StatusOK)
	objs := r.lista()
	if len(objs) != 30 {
		t.Fatalf("esperava 30 itens de estoque (seed), veio %d", len(objs))
	}
	for _, obj := range objs {
		exigirChaves(t, "estoque", obj, camposEstoque...)
	}

	var itens []estoqueResp
	r.decodificar(&itens)
	for i := 1; i < len(itens); i++ {
		if itens[i-1].Material >= itens[i].Material {
			t.Fatalf("estoque deveria vir ordenado por material: %s antes de %s", itens[i-1].Material, itens[i].Material)
		}
	}

	m001 := itens[0]
	igual(t, "material", m001.Material, "M001")
	igual(t, "descricao", m001.Descricao, "Quadro aço aro 26")
	quaseIgual(t, "quantidade_disponivel", m001.QuantidadeDisponivel, 45)
	quaseIgual(t, "estoque_minimo", m001.EstoqueMinimo, 10)
	igual(t, "data_atualizacao", m001.DataAtualizacao, "2026-11-11")

	// saldo_livre = disponível − reservado.
	m002 := itens[1]
	igual(t, "material", m002.Material, "M002")
	quaseIgual(t, "M002 saldo_livre", m002.SaldoLivre, 80)
}

func TestIntegracaoEstoque_ListarSaldoLivreArredondado(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE estoques SET quantidade_disponivel = 10.4, quantidade_reservada = 0.3 WHERE material_codigo = 'M002'")
	igual(t, "saldo_livre", a.estoqueDoMaterial("M002").SaldoLivre, 10.1)
}

// ---------- POST /estoque/{material}/entrada ----------

func TestIntegracaoEstoque_Entrada(t *testing.T) {
	a := novoAmbienteNaData(t, "2026-11-20")
	r := a.post("/estoque/M001/entrada", map[string]any{"quantidade": 50}).exigirStatus(http.StatusOK)
	exigirChaves(t, "estoque", r.objeto(), camposEstoque...)

	var e estoqueResp
	r.decodificar(&e)
	igual(t, "material", e.Material, "M001")
	igual(t, "descricao", e.Descricao, "Quadro aço aro 26")
	quaseIgual(t, "quantidade_disponivel", e.QuantidadeDisponivel, 95)
	quaseIgual(t, "quantidade_reservada", e.QuantidadeReservada, 0)
	quaseIgual(t, "estoque_minimo", e.EstoqueMinimo, 10)
	quaseIgual(t, "saldo_livre", e.SaldoLivre, 95)
	// data_atualizacao passa a ser a data de referência, não o relógio do servidor.
	igual(t, "data_atualizacao", e.DataAtualizacao, "2026-11-20")

	// Persistido: GET /estoque e o banco refletem a entrada.
	depois := a.estoqueDoMaterial("M001")
	quaseIgual(t, "GET quantidade_disponivel", depois.QuantidadeDisponivel, 95)
	igual(t, "GET data_atualizacao", depois.DataAtualizacao, "2026-11-20")

	var m model.Estoque
	if err := a.db.Where("material_codigo = ?", "M001").First(&m).Error; err != nil {
		t.Fatal(err)
	}
	quaseIgual(t, "banco quantidade_disponivel", m.QuantidadeDisponivel, 95)

	// Os demais materiais não mudam.
	quaseIgual(t, "M002 inalterado", a.estoqueDoMaterial("M002").QuantidadeDisponivel, 82)
	igual(t, "M002 data inalterada", a.estoqueDoMaterial("M002").DataAtualizacao, "2026-11-11")
}

func TestIntegracaoEstoque_EntradaMantemReservado(t *testing.T) {
	a := novoAmbiente(t)
	var e estoqueResp
	a.post("/estoque/M002/entrada", map[string]any{"quantidade": 10}).exigirStatus(http.StatusOK).decodificar(&e)
	quaseIgual(t, "quantidade_disponivel", e.QuantidadeDisponivel, 92)
	quaseIgual(t, "quantidade_reservada", e.QuantidadeReservada, 2)
	quaseIgual(t, "saldo_livre", e.SaldoLivre, 90)
}

func TestIntegracaoEstoque_EntradasFracionadasSomamSemRuido(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE estoques SET quantidade_disponivel = 0.1 WHERE material_codigo = 'M003'")
	var e estoqueResp
	a.post("/estoque/M003/entrada", `{"quantidade": 0.2}`).exigirStatus(http.StatusOK).decodificar(&e)
	igual(t, "quantidade_disponivel", e.QuantidadeDisponivel, 0.3)
	a.post("/estoque/M003/entrada", `{"quantidade": 1.25}`).exigirStatus(http.StatusOK).decodificar(&e)
	igual(t, "quantidade_disponivel", e.QuantidadeDisponivel, 1.55)
	igual(t, "GET quantidade_disponivel", a.estoqueDoMaterial("M003").QuantidadeDisponivel, 1.55)
}

func TestIntegracaoEstoque_EntradaRefleteNaSimulacao(t *testing.T) {
	a := novoAmbiente(t)
	// P001 usa M002 no seed.
	antes := a.estoqueDoMaterial("M002").SaldoLivre
	a.post("/estoque/M002/entrada", map[string]any{"quantidade": 5}).exigirStatus(http.StatusOK)

	var sim struct {
		Componentes []struct {
			Material   string  `json:"material"`
			SaldoLivre float64 `json:"saldo_livre"`
		} `json:"componentes"`
	}
	a.post("/produtos/P001/simulacao", map[string]any{"quantidade": 1}).exigirStatus(http.StatusOK).decodificar(&sim)
	for _, c := range sim.Componentes {
		if c.Material == "M002" {
			quaseIgual(t, "saldo_livre na simulação", c.SaldoLivre, antes+5)
			return
		}
	}
	t.Fatal("M002 ausente da simulação do P001")
}

func TestIntegracaoEstoque_EntradaRequisicaoInvalida(t *testing.T) {
	casos := []struct {
		nome   string
		corpo  any
		codigo string
	}{
		{"JSON malformado", `{"quantidade": `, "JSON_INVALIDO"},
		{"tipo errado", `{"quantidade": "dez"}`, "JSON_INVALIDO"},
		{"sem corpo", nil, "JSON_INVALIDO"},
		{"sem quantidade", `{}`, "CAMPOS_INVALIDOS"},
		{"quantidade nula", `{"quantidade": null}`, "CAMPOS_INVALIDOS"},
		{"quantidade zero", `{"quantidade": 0}`, "QUANTIDADE_INVALIDA"},
		{"quantidade negativa", `{"quantidade": -3.5}`, "QUANTIDADE_INVALIDA"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente(t)
			e := a.post("/estoque/M001/entrada", c.corpo).exigirErro(http.StatusBadRequest, c.codigo)
			if c.codigo != "JSON_INVALIDO" {
				igualSlice(t, "campos", e.campos(), []string{"quantidade"})
			}
			// Nada foi alterado.
			depois := a.estoqueDoMaterial("M001")
			quaseIgual(t, "quantidade_disponivel", depois.QuantidadeDisponivel, 45)
			igual(t, "data_atualizacao", depois.DataAtualizacao, "2026-11-11")
		})
	}
}

func TestIntegracaoEstoque_EntradaMaterialNaoEncontrado(t *testing.T) {
	a := novoAmbiente(t)
	a.post("/estoque/M999/entrada", map[string]any{"quantidade": 1}).exigirErro(http.StatusNotFound, "MATERIAL_NAO_ENCONTRADO")
}

func TestIntegracaoEstoque_EntradaMaterialSemRegistroDeEstoque(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("DELETE FROM estoques WHERE material_codigo = 'M030'")
	a.post("/estoque/M030/entrada", map[string]any{"quantidade": 1}).exigirErro(http.StatusNotFound, "MATERIAL_NAO_ENCONTRADO")
}
