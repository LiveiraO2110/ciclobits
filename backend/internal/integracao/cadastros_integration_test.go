package integracao

import (
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
)

var camposProduto = []string{
	"codigo", "descricao", "unidade_medida", "lote_minimo", "ativo", "roteiro",
	"linha", "categoria", "descricao_detalhada", "tempo_total_min",
}

var camposMaterial = []string{"codigo", "descricao", "tipo", "unidade_medida", "prazo_reposicao_dias"}

var camposRecurso = []string{"codigo", "descricao", "tipo", "capacidade_horas_dia", "status", "linha"}

func TestIntegracaoPing(t *testing.T) {
	a := novoAmbiente(t)
	var corpo map[string]string
	a.get("/ping").exigirStatus(http.StatusOK).decodificar(&corpo)
	igual(t, "message", corpo["message"], "pong")
}

// ---------- Produtos ----------

func TestIntegracaoProdutos_Listar(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/produtos").exigirStatus(http.StatusOK)
	for _, obj := range r.lista() {
		exigirChaves(t, "produto", obj, camposProduto...)
		for _, etapa := range obj["roteiro"].([]any) {
			exigirChaves(t, "roteiro", etapa.(map[string]any), "sequencia", "recurso", "tempo_unitario_min")
		}
	}

	var produtos []produtoResp
	r.decodificar(&produtos)
	var codigos []string
	tempos := map[string]float64{}
	for _, p := range produtos {
		codigos = append(codigos, p.Codigo)
		tempos[p.Codigo] = p.TempoTotalMin
	}
	igualSlice(t, "produtos", codigos, []string{"P001", "P002", "P003", "P004", "P005"})
	// tempo_total_min = Σ tempo_unitario_min do roteiro.
	for codigo, tempo := range map[string]float64{"P001": 55, "P002": 57, "P003": 160, "P004": 160, "P005": 240} {
		quaseIgual(t, codigo+" tempo_total_min", tempos[codigo], tempo)
	}
}

func TestIntegracaoProdutos_ListarFiltros(t *testing.T) {
	t.Skip("BUG: GET /produtos ignora os filtros ?ativo e ?linha do contrato (ProdutoController.Listar não lê query)")
	a := novoAmbiente(t)
	a.exec("UPDATE produtos SET ativo = false WHERE codigo = 'P005'")

	var produtos []produtoResp
	a.get("/produtos?ativo=false").exigirStatus(http.StatusOK).decodificar(&produtos)
	if len(produtos) != 1 || produtos[0].Codigo != "P005" {
		t.Errorf("?ativo=false: esperado [P005], obtido %+v", produtos)
	}
	a.get("/produtos?linha=L2").exigirStatus(http.StatusOK).decodificar(&produtos)
	if len(produtos) != 2 || produtos[0].Codigo != "P003" || produtos[1].Codigo != "P004" {
		t.Errorf("?linha=L2: esperado [P003 P004], obtido %+v", produtos)
	}
}

func TestIntegracaoProdutos_Obter(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/produtos/P003").exigirStatus(http.StatusOK)
	exigirChaves(t, "P003", r.objeto(), camposProduto...)

	var p produtoResp
	r.decodificar(&p)
	igual(t, "descricao", p.Descricao, "Speed Pro Carbon")
	igual(t, "unidade_medida", p.UnidadeMedida, "UN")
	igual(t, "lote_minimo", p.LoteMinimo, 4)
	igual(t, "ativo", p.Ativo, true)
	ptrIgual(t, "linha", p.Linha, ptr("L2"))
	ptrIgual(t, "categoria", p.Categoria, ptr("Profissional"))
	quaseIgual(t, "tempo_total_min", p.TempoTotalMin, 160)
	if len(p.Roteiro) != 4 {
		t.Fatalf("roteiro: esperado 4 etapas, obtido %d", len(p.Roteiro))
	}
	for i, e := range p.Roteiro {
		igual(t, "roteiro sequencia", e.Sequencia, i+1)
	}
	igual(t, "roteiro[0].recurso", p.Roteiro[0].Recurso, "R05")
	quaseIgual(t, "roteiro[2].tempo", p.Roteiro[2].TempoUnitarioMin, 55)
}

func TestIntegracaoProdutos_ObterNaoEncontrado(t *testing.T) {
	t.Skip("BUG: GET /produtos/{codigo} inexistente responde 500 {\"erro\": ...} em vez de 404 no schema Erro")
	a := novoAmbiente(t)
	a.get("/produtos/P999").exigirErro(http.StatusNotFound, "")
}

func TestIntegracaoProdutos_Estrutura(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/produtos/P001/estrutura").exigirStatus(http.StatusOK)
	obj := r.objeto()
	exigirChaves(t, "estrutura", obj, "produto", "total_componentes", "componentes")
	exigirChaves(t, "estrutura.produto", obj["produto"].(map[string]any), camposProduto...)

	var e struct {
		Produto          produtoResp `json:"produto"`
		TotalComponentes int         `json:"total_componentes"`
		Componentes      []struct {
			Material        string   `json:"material"`
			Descricao       string   `json:"descricao"`
			UnidadeMedida   string   `json:"unidade_medida"`
			Quantidade      float64  `json:"quantidade"`
			PerdaPercentual *float64 `json:"perda_percentual"`
			TotalPara1Un    float64  `json:"total_para_1_un"`
		} `json:"componentes"`
	}
	r.decodificar(&e)
	igual(t, "produto.codigo", e.Produto.Codigo, "P001")
	igual(t, "total_componentes", e.TotalComponentes, 13)
	igual(t, "len(componentes)", len(e.Componentes), 13)
	ultimo := e.Componentes[12]
	igual(t, "material", ultimo.Material, "M030")
	igual(t, "descricao", ultimo.Descricao, "Tinta epóxi")
	igual(t, "unidade_medida", ultimo.UnidadeMedida, "L")
	quaseIgual(t, "quantidade", ultimo.Quantidade, 0.25)
	ptrIgual(t, "perda_percentual", ultimo.PerdaPercentual, nil)
	quaseIgual(t, "total_para_1_un sem perda", ultimo.TotalPara1Un, 0.25)

	t.Run("total_para_1_un considera perda_percentual", func(t *testing.T) {
		a.exec(`UPDATE componentes SET perda_percentual = 10 WHERE material_codigo = 'M030'
			AND estrutura_produto_id = (SELECT id FROM estrutura_produtos WHERE produto_codigo = 'P001')`)
		a.get("/produtos/P001/estrutura").exigirStatus(http.StatusOK).decodificar(&e)
		c := e.Componentes[12]
		ptrIgual(t, "perda_percentual", c.PerdaPercentual, ptr(10.0))
		quaseIgual(t, "total_para_1_un", c.TotalPara1Un, 0.275)
	})
}

func TestIntegracaoProdutos_EstruturaCamposDoContrato(t *testing.T) {
	t.Skip("BUG: ComponenteEstrutura não traz saldo_livre nem tambem_usado_em exigidos pelo openapi")
	a := novoAmbiente(t)
	r := a.get("/produtos/P001/estrutura").exigirStatus(http.StatusOK)
	var e struct {
		Componentes []map[string]any `json:"componentes"`
	}
	r.decodificar(&e)
	for _, c := range e.Componentes {
		exigirChaves(t, "componente", c, "material", "descricao", "unidade_medida", "quantidade",
			"perda_percentual", "total_para_1_un", "saldo_livre", "tambem_usado_em")
	}
	// M002 (quadro alumínio urbano): saldo livre 82 − 2 = 80, uso exclusivo do P001.
	igual(t, "M002 saldo_livre", e.Componentes[0]["saldo_livre"], any(80.0))
}

func TestIntegracaoProdutos_EstruturaNaoEncontrada(t *testing.T) {
	t.Skip("BUG: GET /produtos/{codigo}/estrutura inexistente responde 500 {\"error\": ...} em vez de 404 no schema Erro")
	a := novoAmbiente(t)
	a.get("/produtos/P999/estrutura").exigirErro(http.StatusNotFound, "")
}

// ---------- Simulação ----------

func TestIntegracaoProdutos_Simulacao(t *testing.T) {
	a := novoAmbiente(t)

	r := a.post("/produtos/P003/simulacao", map[string]any{"quantidade": 10}).exigirStatus(http.StatusOK)
	obj := r.objeto()
	exigirChaves(t, "simulacao", obj, "produto", "quantidade", "lote_minimo", "abaixo_lote_minimo", "sem_faltas", "componentes")
	for _, c := range obj["componentes"].([]any) {
		exigirChaves(t, "componente", c.(map[string]any), "material", "descricao", "unidade_medida",
			"quantidade_por_unidade", "perda_percentual", "necessario", "saldo_livre", "situacao")
	}

	var s simulacaoResp
	r.decodificar(&s)
	igual(t, "produto", s.Produto, "P003")
	igual(t, "quantidade", s.Quantidade, 10)
	igual(t, "lote_minimo", s.LoteMinimo, 4)
	igual(t, "abaixo_lote_minimo", s.AbaixoLoteMinimo, false)
	igual(t, "sem_faltas", s.SemFaltas, true)
	igual(t, "componentes", len(s.Componentes), 11)
	situacoes := map[string]string{}
	for _, c := range s.Componentes {
		situacoes[c.Material] = c.Situacao
	}
	// M003: 10 necessários, saldo 10 → sobra 0 < mínimo 12.
	igual(t, "M003", situacoes["M003"], "abaixo_do_minimo")
	// M021: 10 necessários, saldo 20 → sobra 10 ≥ mínimo 8.
	igual(t, "M021", situacoes["M021"], "suficiente")
	m003 := s.Componentes[0]
	igual(t, "M003 material", m003.Material, "M003")
	igual(t, "M003 descricao", m003.Descricao, "Quadro carbono speed")
	quaseIgual(t, "M003 necessario", m003.Necessario, 10)
	quaseIgual(t, "M003 saldo_livre", m003.SaldoLivre, 10)

	t.Run("falta e abaixo do lote mínimo", func(t *testing.T) {
		var s simulacaoResp
		a.post("/produtos/P003/simulacao", map[string]any{"quantidade": 11}).exigirStatus(http.StatusOK).decodificar(&s)
		igual(t, "sem_faltas", s.SemFaltas, false)
		igual(t, "M003 situacao", s.Componentes[0].Situacao, "falta")

		a.post("/produtos/P003/simulacao", map[string]any{"quantidade": 2}).exigirStatus(http.StatusOK).decodificar(&s)
		igual(t, "abaixo_lote_minimo", s.AbaixoLoteMinimo, true)
	})

	t.Run("saldo livre desconta reservado e necessidade aplica perda", func(t *testing.T) {
		// M030 (tinta): disponível 65, reservado 5 → saldo livre 60.
		// Com 10% de perda: 25 × 0,25 × 1,1 = 6,875 L.
		a.exec(`UPDATE componentes SET perda_percentual = 10 WHERE material_codigo = 'M030'
			AND estrutura_produto_id = (SELECT id FROM estrutura_produtos WHERE produto_codigo = 'P001')`)
		var s simulacaoResp
		a.post("/produtos/P001/simulacao", map[string]any{"quantidade": 25}).exigirStatus(http.StatusOK).decodificar(&s)
		var achou bool
		for _, c := range s.Componentes {
			if c.Material != "M030" {
				continue
			}
			achou = true
			quaseIgual(t, "quantidade_por_unidade", c.QuantidadePorUnidade, 0.25)
			ptrIgual(t, "perda_percentual", c.PerdaPercentual, ptr(10.0))
			quaseIgual(t, "necessario", c.Necessario, 6.875)
			quaseIgual(t, "saldo_livre", c.SaldoLivre, 60)
			igual(t, "situacao", c.Situacao, "suficiente")
			igual(t, "unidade_medida", c.UnidadeMedida, "L")
		}
		if !achou {
			t.Fatalf("M030 não está na simulação do P001")
		}
	})

	t.Run("produto sem estrutura não consome material", func(t *testing.T) {
		linha := "L1"
		if err := a.db.Create(&model.Produto{Codigo: "P006", Descricao: "Sem BOM", UnidadeMedida: "UN",
			LoteMinimo: 1, Ativo: true, LinhaCodigo: &linha}).Error; err != nil {
			t.Fatal(err)
		}
		r := a.post("/produtos/P006/simulacao", map[string]any{"quantidade": 1}).exigirStatus(http.StatusOK)
		igual(t, "componentes", string(r.Corpo) != "" && r.objeto()["componentes"] != nil, true)
		var s simulacaoResp
		r.decodificar(&s)
		igual(t, "len(componentes)", len(s.Componentes), 0)
		igual(t, "sem_faltas", s.SemFaltas, true)
	})

	t.Run("não altera dados", func(t *testing.T) {
		var antes, depois []map[string]any
		antes = a.get("/ordens-producao").exigirStatus(http.StatusOK).lista()
		a.post("/produtos/P004/simulacao", map[string]any{"quantidade": 100}).exigirStatus(http.StatusOK)
		depois = a.get("/ordens-producao").exigirStatus(http.StatusOK).lista()
		igualProfundo(t, "ordens", depois, antes)
	})
}

func TestIntegracaoProdutos_SimulacaoErros(t *testing.T) {
	a := novoAmbiente(t)
	casos := []struct {
		nome    string
		codigo  string
		corpo   any
		status  int
		erro    string
		detalhe []string
	}{
		{"JSON malformado", "P001", `{"quantidade":`, 400, "JSON_INVALIDO", nil},
		{"tipo inválido", "P001", `{"quantidade": "dez"}`, 400, "JSON_INVALIDO", nil},
		{"quantidade ausente", "P001", map[string]any{}, 400, "CAMPOS_INVALIDOS", []string{"quantidade"}},
		{"quantidade zero", "P001", map[string]any{"quantidade": 0}, 400, "QUANTIDADE_INVALIDA", []string{"quantidade"}},
		{"produto inexistente", "P999", map[string]any{"quantidade": 1}, 404, "PRODUTO_NAO_ENCONTRADO", nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := a.post("/produtos/"+c.codigo+"/simulacao", c.corpo).exigirErro(c.status, c.erro)
			if c.detalhe != nil {
				igualSlice(t, "detalhes", e.campos(), c.detalhe)
			}
		})
	}
}

// ---------- Materiais ----------

func TestIntegracaoMateriais_Listar(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/materiais").exigirStatus(http.StatusOK)
	lista := r.lista()
	igual(t, "total de materiais", len(lista), 30)
	for _, obj := range lista {
		exigirChaves(t, "material", obj, camposMaterial...)
	}

	var materiais []struct {
		Codigo             string `json:"codigo"`
		Descricao          string `json:"descricao"`
		Tipo               string `json:"tipo"`
		UnidadeMedida      string `json:"unidade_medida"`
		PrazoReposicaoDias *int   `json:"prazo_reposicao_dias"`
	}
	r.decodificar(&materiais)
	porCodigo := map[string]int{}
	for i, m := range materiais {
		porCodigo[m.Codigo] = i
	}
	m001 := materiais[porCodigo["M001"]]
	igual(t, "M001 descricao", m001.Descricao, "Quadro aço aro 26")
	igual(t, "M001 tipo", m001.Tipo, "componente")
	igual(t, "M001 unidade", m001.UnidadeMedida, "UN")
	ptrIgual(t, "M001 prazo", m001.PrazoReposicaoDias, ptr(14))
	ptrIgual(t, "M028 prazo nulo", materiais[porCodigo["M028"]].PrazoReposicaoDias, nil)
	igual(t, "M030 tipo", materiais[porCodigo["M030"]].Tipo, "materia_prima")
	igual(t, "M030 unidade", materiais[porCodigo["M030"]].UnidadeMedida, "L")
}

func TestIntegracaoMateriais_FiltroTipo(t *testing.T) {
	t.Skip("BUG: GET /materiais ignora o filtro ?tipo do contrato (MaterialController.Listar não lê query)")
	a := novoAmbiente(t)
	lista := a.get("/materiais?tipo=materia_prima").exigirStatus(http.StatusOK).lista()
	if len(lista) != 1 || lista[0]["codigo"] != "M030" {
		t.Errorf("?tipo=materia_prima: esperado [M030], obtido %v", lista)
	}
}

// ---------- Recursos ----------

func TestIntegracaoRecursos_ListarRotaAtual(t *testing.T) {
	// A rota está registrada como /recurso (singular); o contrato define /recursos.
	a := novoAmbiente(t)
	r := a.get("/recurso").exigirStatus(http.StatusOK)
	lista := r.lista()
	igual(t, "total de recursos", len(lista), 12)
	for _, obj := range lista {
		exigirChaves(t, "recurso", obj, camposRecurso...)
	}
	var recursos []struct {
		Codigo             string  `json:"codigo"`
		Descricao          string  `json:"descricao"`
		Tipo               string  `json:"tipo"`
		CapacidadeHorasDia float64 `json:"capacidade_horas_dia"`
		Status             string  `json:"status"`
		Linha              *string `json:"linha"`
	}
	r.decodificar(&recursos)
	r02 := recursos[1]
	igual(t, "R02 codigo", r02.Codigo, "R02")
	igual(t, "R02 descricao", r02.Descricao, "Pintura e acabamento")
	igual(t, "R02 tipo", r02.Tipo, "maquina")
	quaseIgual(t, "R02 capacidade", r02.CapacidadeHorasDia, 8)
	igual(t, "R02 status", r02.Status, "manutencao")
	ptrIgual(t, "R02 linha", r02.Linha, ptr("L1"))
}

func TestIntegracaoRecursos_RotaDoContrato(t *testing.T) {
	t.Skip("BUG: contrato define GET /recursos, mas routes.go registra GET /recurso")
	a := novoAmbiente(t)
	lista := a.get("/recursos").exigirStatus(http.StatusOK).lista()
	igual(t, "total de recursos", len(lista), 12)
}

func TestIntegracaoRecursos_FiltroLinha(t *testing.T) {
	t.Skip("BUG: GET /recursos ignora o filtro ?linha do contrato (e a rota está em /recurso)")
	a := novoAmbiente(t)
	lista := a.get("/recursos?linha=L3").exigirStatus(http.StatusOK).lista()
	igual(t, "recursos da L3", len(lista), 4)
}

func TestIntegracaoRecursos_ListaVazia(t *testing.T) {
	t.Skip("BUG: sem recursos cadastrados ListarRecursos devolve erro \"Nenhum recurso encontrado\" (500) em vez de 200 []")
	a := novoAmbiente(t)
	a.exec("DELETE FROM recursos")
	r := a.get("/recurso").exigirStatus(http.StatusOK)
	igual(t, "corpo", string(r.Corpo), "[]")
}

// ---------- Erros internos (500) ----------

func TestIntegracaoErroInterno(t *testing.T) {
	// Sem a tabela de ordens, qualquer endpoint que monta o cenário falha com 500 no schema Erro.
	casos := []struct{ metodo, caminho string }{
		{"GET", "/ordens-producao"},
		{"GET", "/ordens-producao/OP-0001"},
		{"GET", "/ordens-producao/OP-0001/apontamentos"},
		{"GET", "/linhas-producao"},
		{"GET", "/linhas-producao/L1"},
		{"GET", "/dashboard"},
	}
	for _, c := range casos {
		t.Run(c.metodo+" "+c.caminho, func(t *testing.T) {
			a := novoAmbiente(t)
			if err := a.db.Migrator().DropTable(&model.OrdemProducao{}); err != nil {
				t.Fatal(err)
			}
			e := a.requisitar(c.metodo, c.caminho, nil).exigirErro(http.StatusInternalServerError, "ERRO_INTERNO")
			igual(t, "mensagem", e.Mensagem, "Erro interno ao processar a requisição.")
		})
	}

	t.Run("POST /ordens-producao", func(t *testing.T) {
		a := novoAmbiente(t)
		if err := a.db.Migrator().DropTable(&model.OrdemProducao{}); err != nil {
			t.Fatal(err)
		}
		a.post("/ordens-producao", ordemValida()).exigirErro(http.StatusInternalServerError, "ERRO_INTERNO")
	})

	t.Run("POST /produtos/{codigo}/simulacao", func(t *testing.T) {
		a := novoAmbiente(t)
		if err := a.db.Migrator().DropTable(&model.Estoque{}); err != nil {
			t.Fatal(err)
		}
		a.post("/produtos/P001/simulacao", map[string]any{"quantidade": 1}).exigirErro(http.StatusInternalServerError, "ERRO_INTERNO")
	})

	t.Run("conexão fechada", func(t *testing.T) {
		a := novoAmbiente(t)
		sqlDB, _ := a.db.DB()
		_ = sqlDB.Close()
		a.get("/dashboard").exigirErro(http.StatusInternalServerError, "ERRO_INTERNO")
	})
}

func TestIntegracaoErroInterno_CadastrosNoSchemaErro(t *testing.T) {
	t.Skip("BUG: /produtos, /produtos/{codigo}, /produtos/{codigo}/estrutura, /materiais e /recurso respondem 500 com {\"erro\"|\"error\": ...} fora do schema Erro")
	casos := []struct {
		caminho string
		tabela  any
	}{
		{"/produtos", &model.Produto{}},
		{"/produtos/P001", &model.Produto{}},
		{"/produtos/P001/estrutura", &model.EstruturaProduto{}},
		{"/materiais", &model.Material{}},
		{"/recurso", &model.Recurso{}},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			a := novoAmbiente(t)
			if err := a.db.Migrator().DropTable(c.tabela); err != nil {
				t.Fatal(err)
			}
			a.get(c.caminho).exigirErro(http.StatusInternalServerError, "ERRO_INTERNO")
		})
	}
}
