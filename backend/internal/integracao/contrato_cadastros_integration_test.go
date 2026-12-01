package integracao

import (
	"net/http"
	"sort"
	"testing"

	"ciclobits/internal/app/persistence/model"
)

// Casos que cobrem as correções de divergência com o openapi em /produtos, /materiais e /recursos.

type componenteEstruturaResp struct {
	Material      string   `json:"material"`
	SaldoLivre    float64  `json:"saldo_livre"`
	TambemUsadoEm []string `json:"tambem_usado_em"`
}

type estruturaResp struct {
	TotalComponentes int                       `json:"total_componentes"`
	Componentes      []componenteEstruturaResp `json:"componentes"`
}

func TestIntegracaoProdutos_FiltroAtivoInvalido(t *testing.T) {
	a := novoAmbiente(t)
	e := a.get("/produtos?ativo=talvez").exigirErro(http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if len(e.Detalhes) != 1 || e.Detalhes[0].Campo != "ativo" {
		t.Errorf("detalhes = %+v, esperado campo ativo", e.Detalhes)
	}
}

func TestIntegracaoProdutos_FiltrosCombinados(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE produtos SET ativo = false WHERE codigo = 'P004'")
	var produtos []produtoResp
	a.get("/produtos?linha=L2&ativo=true").exigirStatus(http.StatusOK).decodificar(&produtos)
	if len(produtos) != 1 || produtos[0].Codigo != "P003" {
		t.Errorf("?linha=L2&ativo=true: esperado [P003], obtido %+v", produtos)
	}
	igual(t, "linha inexistente", string(a.get("/produtos?linha=L9").exigirStatus(http.StatusOK).Corpo), "[]")
}

// tambem_usado_em deve listar, em ordem, exatamente os outros produtos cuja estrutura usa o material.
func TestIntegracaoProdutos_EstruturaTambemUsadoEm(t *testing.T) {
	a := novoAmbiente(t)

	var produtos []produtoResp
	a.get("/produtos").exigirStatus(http.StatusOK).decodificar(&produtos)
	usadoPor := map[string][]string{}
	for _, p := range produtos {
		var e estruturaResp
		a.get("/produtos/" + p.Codigo + "/estrutura").exigirStatus(http.StatusOK).decodificar(&e)
		for _, c := range e.Componentes {
			usadoPor[c.Material] = append(usadoPor[c.Material], p.Codigo)
		}
	}

	var e estruturaResp
	a.get("/produtos/P001/estrutura").exigirStatus(http.StatusOK).decodificar(&e)
	compartilhados := 0
	for _, c := range e.Componentes {
		esperado := []string{}
		for _, p := range usadoPor[c.Material] {
			if p != "P001" {
				esperado = append(esperado, p)
			}
		}
		sort.Strings(esperado)
		igualSlice(t, c.Material+" tambem_usado_em", c.TambemUsadoEm, esperado)
		if len(esperado) > 0 {
			compartilhados++
		}
	}
	if compartilhados == 0 {
		t.Error("o seed deveria ter ao menos um material do P001 compartilhado com outro produto")
	}
}

func TestIntegracaoProdutos_EstruturaSaldoLivreReflexoDoEstoque(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE estoques SET quantidade_disponivel = 10.4, quantidade_reservada = 0.3 WHERE material_codigo = 'M002'")
	var e estruturaResp
	a.get("/produtos/P001/estrutura").exigirStatus(http.StatusOK).decodificar(&e)
	igual(t, "material", e.Componentes[0].Material, "M002")
	// Arredondado: 10.4 − 0.3 = 10.1 (sem ruído de ponto flutuante).
	igual(t, "saldo_livre", e.Componentes[0].SaldoLivre, 10.1)
}

func TestIntegracaoProdutos_EstruturaProdutoSemEstrutura(t *testing.T) {
	a := novoAmbiente(t)
	linha := "L1"
	if err := a.db.Create(&model.Produto{Codigo: "P006", Descricao: "Sem BOM", UnidadeMedida: "UN",
		LoteMinimo: 1, Ativo: true, LinhaCodigo: &linha}).Error; err != nil {
		t.Fatal(err)
	}
	r := a.get("/produtos/P006/estrutura").exigirStatus(http.StatusOK)
	var e estruturaResp
	r.decodificar(&e)
	igual(t, "total_componentes", e.TotalComponentes, 0)
	if comps, ok := r.objeto()["componentes"].([]any); !ok || len(comps) != 0 {
		t.Errorf("componentes = %v, esperado []", r.objeto()["componentes"])
	}
}

func TestIntegracaoMateriais_FiltroTipoInvalido(t *testing.T) {
	a := novoAmbiente(t)
	e := a.get("/materiais?tipo=parafuso").exigirErro(http.StatusBadRequest, "TIPO_INVALIDO")
	if len(e.Detalhes) != 1 || e.Detalhes[0].Campo != "tipo" {
		t.Errorf("detalhes = %+v, esperado campo tipo", e.Detalhes)
	}
}

func TestIntegracaoRecursos_FiltroLinhaInexistente(t *testing.T) {
	a := novoAmbiente(t)
	igual(t, "corpo", string(a.get("/recursos?linha=L9").exigirStatus(http.StatusOK).Corpo), "[]")
}
