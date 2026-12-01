package integracao

import (
	"fmt"
	"net/http"
	"testing"
)

// Valores esperados derivados do seed com data de referência 2026-11-11.
//
// Reserva por prazo (saldo livre consumido na ordem de data_entrega):
// PED-1001 (11-20) → PED-1005 (11-25) → PED-1002 (11-28) → PED-1003 (12-05)
// → PED-1004 (12-10, falta 6 de M007) → PED-1007 (12-12, falta 6 de M003)
// → PED-1006 (12-18, falta 19 de M009).

func TestIntegracaoOrdens_ListarTodasComCamposCalculados(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/ordens-producao").exigirStatus(http.StatusOK)

	for i, obj := range r.lista() {
		exigirChaves(t, fmt.Sprintf("ordem[%d]", i), obj, camposOrdem...)
	}

	var ordens []ordemResp
	r.decodificar(&ordens)
	// Ordenadas por linha e sequência.
	igualSlice(t, "ordem da lista", numeros(ordens), []string{
		"OP-0001", "OP-0002", "OP-0003", "OP-0008", "OP-0009", // L1
		"OP-0004", "OP-0005", // L2
		"OP-0006", "OP-0007", // L3
	})

	type esperado struct {
		atrasada bool
		folga    *int
		aviso    *string
		restante int
		perc     int
	}
	esperados := map[string]esperado{
		"OP-0001": {false, ptr(8), nil, 12, 70},
		"OP-0002": {false, ptr(6), nil, 30, 0},
		"OP-0003": {false, ptr(14), ptr("Falta material - Roda aro 26 (19 un)"), 60, 0},
		"OP-0004": {true, ptr(19), nil, 8, 33},
		"OP-0005": {false, ptr(13), ptr("Falta material - Garfo com suspensão MTB (6 un)"), 20, 0},
		"OP-0006": {false, ptr(-3), nil, 15, 0},
		"OP-0007": {false, ptr(4), nil, 0, 100},
		"OP-0008": {false, nil, nil, 1, 90},
		"OP-0009": {false, ptr(26), nil, 10, 0}, // cancelada: não conta como atrasada
	}
	for _, o := range ordens {
		e := esperados[o.Numero]
		igual(t, o.Numero+" atrasada", o.Atrasada, e.atrasada)
		ptrIgual(t, o.Numero+" dias_de_folga", o.DiasDeFolga, e.folga)
		ptrIgual(t, o.Numero+" aviso_material", o.AvisoMaterial, e.aviso)
		igual(t, o.Numero+" quantidade_restante", o.QuantidadeRestante, e.restante)
		igual(t, o.Numero+" percentual_produzido", o.PercentualProduzido, e.perc)
	}
}

func TestIntegracaoOrdens_Filtros(t *testing.T) {
	a := novoAmbiente(t)
	casos := []struct {
		nome     string
		query    string
		esperado []string
	}{
		{"por linha", "?linha=L2", []string{"OP-0004", "OP-0005"}},
		{"status separado por vírgula", "?status=concluida,cancelada", []string{"OP-0008", "OP-0009", "OP-0007"}},
		{"status repetido", "?status=liberada&status=em_producao", []string{"OP-0001", "OP-0002", "OP-0004"}},
		{"por pedido", "?pedido=PED-1001", []string{"OP-0001"}},
		{"combinados", "?linha=L1&status=planejada", []string{"OP-0003"}},
		{"sem resultado", "?linha=L9", []string{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := a.get("/ordens-producao" + c.query).exigirStatus(http.StatusOK)
			var ordens []ordemResp
			r.decodificar(&ordens)
			if ordens == nil {
				t.Fatalf("lista vazia deve ser [] e não null: %s", r.Corpo)
			}
			igualSlice(t, "ordens", numeros(ordens), c.esperado)
		})
	}

	t.Run("status inválido", func(t *testing.T) {
		e := a.get("/ordens-producao?status=pausada").exigirErro(http.StatusBadRequest, "STATUS_INVALIDO")
		igualSlice(t, "detalhes", e.campos(), []string{"status"})
	})
}

func TestIntegracaoOrdens_Obter(t *testing.T) {
	a := novoAmbiente(t)

	r := a.get("/ordens-producao/OP-0004").exigirStatus(http.StatusOK)
	exigirChaves(t, "OP-0004", r.objeto(), camposOrdem...)
	var o ordemResp
	r.decodificar(&o)
	igual(t, "produto", o.Produto, "P003")
	igual(t, "produto_descricao", o.ProdutoDescricao, "Speed Pro Carbon")
	ptrIgual(t, "pedido", o.Pedido, ptr("PED-1002"))
	ptrIgual(t, "cliente", o.Cliente, ptr("Bike Point Santa Cruz"))
	ptrIgual(t, "data_entrega_pedido", o.DataEntregaPedido, ptr("2026-11-28"))
	igual(t, "prioridade", o.Prioridade, "alta")
	igual(t, "linha", o.Linha, "L2")
	igual(t, "sequencia_programacao", o.SequenciaProgramacao, 1)
	igual(t, "quantidade_planejada", o.QuantidadePlanejada, 12)
	igual(t, "quantidade_produzida", o.QuantidadeProduzida, 4)
	igual(t, "data_emissao", o.DataEmissao, "2026-10-29")
	igual(t, "data_inicio_prevista", o.DataInicioPrevista, "2026-11-02")
	igual(t, "data_fim_prevista", o.DataFimPrevista, "2026-11-09")
	ptrIgual(t, "data_conclusao", o.DataConclusao, nil)
	igual(t, "status", o.Status, "em_producao")
	igual(t, "atrasada", o.Atrasada, true)
	ptrIgual(t, "dias_de_folga", o.DiasDeFolga, ptr(19))

	t.Run("ordem para estoque não tem pedido, cliente nem folga", func(t *testing.T) {
		var o ordemResp
		a.get("/ordens-producao/OP-0008").exigirStatus(http.StatusOK).decodificar(&o)
		ptrIgual(t, "pedido", o.Pedido, nil)
		ptrIgual(t, "cliente", o.Cliente, nil)
		ptrIgual(t, "data_entrega_pedido", o.DataEntregaPedido, nil)
		ptrIgual(t, "dias_de_folga", o.DiasDeFolga, nil)
		ptrIgual(t, "data_conclusao", o.DataConclusao, ptr("2026-10-16"))
		igual(t, "quantidade_refugada", o.QuantidadeRefugada, 1)
	})

	t.Run("não encontrada", func(t *testing.T) {
		a.get("/ordens-producao/OP-9999").exigirErro(http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
	})
}

func TestIntegracaoOrdens_AtrasadaDependeDaDataDeReferencia(t *testing.T) {
	// Em 2026-11-13 a OP-0001 (fim 11-12, em produção) também está atrasada.
	a := novoAmbienteNaData(t, "2026-11-13")
	var o ordemResp
	a.get("/ordens-producao/OP-0001").exigirStatus(http.StatusOK).decodificar(&o)
	igual(t, "OP-0001 atrasada", o.Atrasada, true)

	// No próprio dia do fim previsto ainda não está atrasada.
	b := novoAmbienteNaData(t, "2026-11-12")
	b.get("/ordens-producao/OP-0001").exigirStatus(http.StatusOK).decodificar(&o)
	igual(t, "OP-0001 atrasada no dia do fim", o.Atrasada, false)
}

func TestIntegracaoOrdens_ReservaAtendePrimeiroPrazoMaisProximo(t *testing.T) {
	a := novoAmbiente(t)
	// Com o seed, PED-1002 (11-28) consome 8 dos 10 quadros M003 e falta para PED-1007.
	var o ordemResp
	a.get("/ordens-producao/OP-0004").exigirStatus(http.StatusOK).decodificar(&o)
	ptrIgual(t, "aviso OP-0004 antes", o.AvisoMaterial, nil)

	// Antecipando a entrega do PED-1007 para antes do PED-1002, ele reserva primeiro
	// e quem fica sem quadro (6 un) é o PED-1002 (OP-0004).
	a.exec("UPDATE pedidos SET data_entrega = ? WHERE numero = ?", "2026-11-21", "PED-1007")
	a.get("/ordens-producao/OP-0004").exigirStatus(http.StatusOK).decodificar(&o)
	ptrIgual(t, "aviso OP-0004 depois", o.AvisoMaterial, ptr("Falta material - Quadro carbono speed (6 un)"))
}

func TestIntegracaoOrdens_NecessidadeConsideraPerdaPercentual(t *testing.T) {
	a := novoAmbiente(t)
	// PED-1004 (P004 × 20) precisa de 20 garfos M007 (saldo 14): falta 6.
	// Com 10% de perda a necessidade vira 22 e a falta 8.
	a.exec(`UPDATE componentes SET perda_percentual = 10
		WHERE material_codigo = 'M007' AND estrutura_produto_id =
		(SELECT id FROM estrutura_produtos WHERE produto_codigo = 'P004')`)
	var o ordemResp
	a.get("/ordens-producao/OP-0005").exigirStatus(http.StatusOK).decodificar(&o)
	ptrIgual(t, "aviso OP-0005", o.AvisoMaterial, ptr("Falta material - Garfo com suspensão MTB (8 un)"))
}

func TestIntegracaoOrdens_SaldoLivreDescontaReservado(t *testing.T) {
	a := novoAmbiente(t)
	// Saldo livre de M007 = 14 − 0. Reservando 4, o saldo livre cai para 10 e a falta sobe para 10.
	a.exec("UPDATE estoques SET quantidade_reservada = 4 WHERE material_codigo = 'M007'")
	var o ordemResp
	a.get("/ordens-producao/OP-0005").exigirStatus(http.StatusOK).decodificar(&o)
	ptrIgual(t, "aviso OP-0005", o.AvisoMaterial, ptr("Falta material - Garfo com suspensão MTB (10 un)"))
}

func ordemValida() map[string]any {
	return map[string]any{
		"produto":              "P001",
		"quantidade_planejada": 20,
		"linha":                "L1",
		"prioridade":           "normal",
		"data_inicio_prevista": "2026-12-01",
		"data_fim_prevista":    "2026-12-05",
	}
}

func comCampos(base map[string]any, campos map[string]any) map[string]any {
	for k, v := range campos {
		if v == nil {
			delete(base, k)
			continue
		}
		base[k] = v
	}
	return base
}

func TestIntegracaoOrdens_Criar(t *testing.T) {
	t.Run("para estoque com número gerado", func(t *testing.T) {
		a := novoAmbiente(t)
		r := a.post("/ordens-producao", comCampos(ordemValida(), map[string]any{
			"observacao":            "lote extra",
			"sequencia_programacao": 1, // readOnly/ignorado
		})).exigirStatus(http.StatusCreated)
		exigirChaves(t, "ordem criada", r.objeto(), camposOrdem...)

		var o ordemResp
		r.decodificar(&o)
		igual(t, "numero", o.Numero, "OP-0010")
		igual(t, "status", o.Status, "planejada")
		igual(t, "quantidade_produzida", o.QuantidadeProduzida, 0)
		igual(t, "quantidade_refugada", o.QuantidadeRefugada, 0)
		igual(t, "quantidade_restante", o.QuantidadeRestante, 20)
		igual(t, "data_emissao", o.DataEmissao, dataReferenciaSeed)
		// L1 tem 3 ordens abertas: a nova entra no fim.
		igual(t, "sequencia_programacao", o.SequenciaProgramacao, 4)
		ptrIgual(t, "pedido", o.Pedido, nil)
		ptrIgual(t, "dias_de_folga", o.DiasDeFolga, nil)
		ptrIgual(t, "observacao", o.Observacao, ptr("lote extra"))
		ptrIgual(t, "data_conclusao", o.DataConclusao, nil)
		igual(t, "produto_descricao", o.ProdutoDescricao, "Urbana Conforto")

		// GET reflete a criação.
		var lida ordemResp
		a.get("/ordens-producao/OP-0010").exigirStatus(http.StatusOK).decodificar(&lida)
		igualProfundo(t, "GET após POST", lida, o)
	})

	t.Run("vinculada a pedido com número informado", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.post("/ordens-producao", comCampos(ordemValida(), map[string]any{
			"numero": "OP-0100", "pedido": "PED-1006", "data_fim_prevista": "2026-12-20",
		})).exigirStatus(http.StatusCreated).decodificar(&o)
		igual(t, "numero", o.Numero, "OP-0100")
		ptrIgual(t, "pedido", o.Pedido, ptr("PED-1006"))
		ptrIgual(t, "cliente", o.Cliente, ptr("Ciclo Sul Distribuidora"))
		ptrIgual(t, "data_entrega_pedido", o.DataEntregaPedido, ptr("2026-12-18"))
		ptrIgual(t, "dias_de_folga", o.DiasDeFolga, ptr(-2))

		var lista []ordemResp
		a.get("/ordens-producao?pedido=PED-1006").exigirStatus(http.StatusOK).decodificar(&lista)
		igualSlice(t, "ordens do pedido", numeros(lista), []string{"OP-0003", "OP-0100"})
	})

	t.Run("ordem para estoque com prazo curto reserva material antes dos pedidos", func(t *testing.T) {
		a := novoAmbiente(t)
		// 4 Speed Pro Carbon com fim em 11-20 consomem 4 dos 10 quadros M003 antes do PED-1002 (11-28),
		// que passa a ter falta de 2.
		var o ordemResp
		a.post("/ordens-producao", comCampos(ordemValida(), map[string]any{
			"produto": "P003", "quantidade_planejada": 4, "linha": "L2",
			"data_inicio_prevista": "2026-11-12", "data_fim_prevista": "2026-11-20",
		})).exigirStatus(http.StatusCreated).decodificar(&o)
		ptrIgual(t, "aviso da nova ordem", o.AvisoMaterial, nil)
		igual(t, "sequencia_programacao", o.SequenciaProgramacao, 3)

		var op4 ordemResp
		a.get("/ordens-producao/OP-0004").exigirStatus(http.StatusOK).decodificar(&op4)
		ptrIgual(t, "aviso OP-0004", op4.AvisoMaterial, ptr("Falta material - Quadro carbono speed (2 un)"))
	})

	t.Run("aceita mesmo com falta de material", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.post("/ordens-producao", comCampos(ordemValida(), map[string]any{
			"produto": "P004", "linha": "L2", "quantidade_planejada": 50,
		})).exigirStatus(http.StatusCreated).decodificar(&o)
		if o.AvisoMaterial == nil {
			t.Errorf("esperava aviso_material para 50 MTB sem garfos suficientes")
		}
	})
}

func TestIntegracaoOrdens_CriarErros(t *testing.T) {
	a := novoAmbiente(t)
	casos := []struct {
		nome    string
		corpo   any
		status  int
		codigo  string
		detalhe []string
	}{
		{"JSON malformado", `{"produto": "P001",`, 400, "JSON_INVALIDO", nil},
		{"tipo errado", `{"produto": 1}`, 400, "JSON_INVALIDO", nil},
		{"campos obrigatórios ausentes", map[string]any{}, 400, "CAMPOS_INVALIDOS",
			[]string{"data_fim_prevista", "data_inicio_prevista", "linha", "prioridade", "produto", "quantidade_planejada"}},
		{"data em formato inválido", comCampos(ordemValida(), map[string]any{"data_fim_prevista": "05/12/2026"}),
			400, "CAMPOS_INVALIDOS", []string{"data_fim_prevista"}},
		{"quantidade zero", comCampos(ordemValida(), map[string]any{"quantidade_planejada": 0}), 400, "QUANTIDADE_INVALIDA", []string{"quantidade_planejada"}},
		{"prioridade fora do domínio", comCampos(ordemValida(), map[string]any{"prioridade": "urgente"}), 400, "PRIORIDADE_INVALIDA", []string{"prioridade"}},
		{"número duplicado", comCampos(ordemValida(), map[string]any{"numero": "OP-0001"}), 409, "NUMERO_DUPLICADO", nil},
		{"produto inexistente", comCampos(ordemValida(), map[string]any{"produto": "P999"}), 422, "PRODUTO_INEXISTENTE", []string{"produto"}},
		{"abaixo do lote mínimo", comCampos(ordemValida(), map[string]any{"quantidade_planejada": 9}), 422, "LOTE_MINIMO_NAO_ATINGIDO", []string{"quantidade_planejada"}},
		{"linha inexistente", comCampos(ordemValida(), map[string]any{"linha": "L9"}), 422, "LINHA_INEXISTENTE", []string{"linha"}},
		{"pedido inexistente", comCampos(ordemValida(), map[string]any{"pedido": "PED-9999"}), 422, "PEDIDO_INEXISTENTE", []string{"pedido"}},
		{"pedido de outro produto", comCampos(ordemValida(), map[string]any{"pedido": "PED-1005"}), 422, "PEDIDO_DE_OUTRO_PRODUTO", []string{"pedido"}},
		{"pedido atendido", comCampos(ordemValida(), map[string]any{"produto": "P005", "pedido": "PED-0998", "linha": "L3"}), 422, "PEDIDO_ENCERRADO", []string{"pedido"}},
		{"pedido cancelado", comCampos(ordemValida(), map[string]any{"produto": "P002", "pedido": "PED-0999"}), 422, "PEDIDO_ENCERRADO", []string{"pedido"}},
		{"fim antes do início", comCampos(ordemValida(), map[string]any{"data_fim_prevista": "2026-11-30"}), 422, "DATAS_INVALIDAS", []string{"data_fim_prevista"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := a.post("/ordens-producao", c.corpo).exigirErro(c.status, c.codigo)
			if c.detalhe != nil {
				igualSlice(t, "detalhes", e.campos(), c.detalhe)
			}
		})
	}

	t.Run("produto inativo", func(t *testing.T) {
		a.exec("UPDATE produtos SET ativo = false WHERE codigo = 'P001'")
		a.post("/ordens-producao", ordemValida()).exigirErro(422, "PRODUTO_INATIVO")
	})

	t.Run("nenhuma ordem foi criada pelos erros", func(t *testing.T) {
		var ordens []ordemResp
		a.get("/ordens-producao").exigirStatus(http.StatusOK).decodificar(&ordens)
		igual(t, "total de ordens", len(ordens), 9)
	})
}

func TestIntegracaoOrdens_Editar(t *testing.T) {
	t.Run("prioridade e observação persistem", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0005", map[string]any{
			"prioridade": "alta", "observacao": nil, "numero": "ignorado", "atrasada": true,
		}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "numero", o.Numero, "OP-0005")
		igual(t, "prioridade", o.Prioridade, "alta")
		ptrIgual(t, "observacao limpa", o.Observacao, nil)

		var lida ordemResp
		a.get("/ordens-producao/OP-0005").exigirStatus(http.StatusOK).decodificar(&lida)
		igualProfundo(t, "GET após PATCH", lida, o)
	})

	t.Run("mudar sequência reordena a linha", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0003", map[string]any{"sequencia_programacao": 1}).
			exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "sequencia OP-0003", o.SequenciaProgramacao, 1)

		var abertas []ordemResp
		a.get("/ordens-producao?linha=L1&status=planejada,liberada,em_producao").exigirStatus(http.StatusOK).decodificar(&abertas)
		igualSlice(t, "fila L1", numeros(abertas), []string{"OP-0003", "OP-0001", "OP-0002"})
		for i, op := range abertas {
			igual(t, op.Numero+" sequencia", op.SequenciaProgramacao, i+1)
		}
	})

	t.Run("sequência acima do total vai para o fim", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0001", map[string]any{"sequencia_programacao": 99}).
			exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "sequencia OP-0001", o.SequenciaProgramacao, 3)
	})

	t.Run("mudar linha sem sequência vai para o fim da nova linha", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0002", map[string]any{"linha": "L2"}).
			exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "linha", o.Linha, "L2")
		igual(t, "sequencia", o.SequenciaProgramacao, 3)

		var l1 []ordemResp
		a.get("/ordens-producao?linha=L1&status=planejada,liberada,em_producao").exigirStatus(http.StatusOK).decodificar(&l1)
		igualSlice(t, "fila L1", numeros(l1), []string{"OP-0001", "OP-0003"})
		igual(t, "OP-0003 renumerada", l1[1].SequenciaProgramacao, 2)
	})

	t.Run("datas recalculam atrasada e folga", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0002", map[string]any{
			"data_inicio_prevista": "2026-11-05", "data_fim_prevista": "2026-11-10",
		}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "atrasada", o.Atrasada, true)
		ptrIgual(t, "dias_de_folga", o.DiasDeFolga, ptr(15))
	})

	t.Run("transições de status permitidas", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.patch("/ordens-producao/OP-0003", map[string]any{"status": "liberada"}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "planejada → liberada", o.Status, "liberada")
		a.patch("/ordens-producao/OP-0003", map[string]any{"status": "em_producao"}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "liberada → em_producao", o.Status, "em_producao")

		// em_producao → concluida grava data_conclusao = data de referência e tira da fila.
		a.patch("/ordens-producao/OP-0001", map[string]any{"status": "concluida"}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "em_producao → concluida", o.Status, "concluida")
		ptrIgual(t, "data_conclusao", o.DataConclusao, ptr(dataReferenciaSeed))
		igual(t, "concluída não fica atrasada", o.Atrasada, false)

		var l1 []ordemResp
		a.get("/ordens-producao?linha=L1&status=planejada,liberada,em_producao").exigirStatus(http.StatusOK).decodificar(&l1)
		igualSlice(t, "fila L1", numeros(l1), []string{"OP-0002", "OP-0003"})
		igual(t, "OP-0002 sobe para 1", l1[0].SequenciaProgramacao, 1)

		a.patch("/ordens-producao/OP-0002", map[string]any{"status": "cancelada"}).exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "liberada → cancelada", o.Status, "cancelada")
	})

	t.Run("erros", func(t *testing.T) {
		a := novoAmbiente(t)
		casos := []struct {
			nome    string
			numero  string
			corpo   any
			status  int
			codigo  string
			detalhe []string
		}{
			{"JSON malformado", "OP-0003", `{"prioridade":`, 400, "JSON_INVALIDO", nil},
			{"corpo vazio", "OP-0003", map[string]any{}, 400, "CAMPOS_INVALIDOS", []string{""}},
			{"prioridade nula", "OP-0003", map[string]any{"prioridade": nil}, 400, "CAMPOS_INVALIDOS", []string{"prioridade"}},
			{"tipo inválido", "OP-0003", map[string]any{"sequencia_programacao": "um"}, 400, "CAMPOS_INVALIDOS", []string{"sequencia_programacao"}},
			{"data inválida", "OP-0003", map[string]any{"data_fim_prevista": "2026-13-40"}, 400, "CAMPOS_INVALIDOS", []string{"data_fim_prevista"}},
			{"prioridade fora do domínio", "OP-0003", map[string]any{"prioridade": "urgente"}, 400, "PRIORIDADE_INVALIDA", nil},
			{"sequência zero", "OP-0003", map[string]any{"sequencia_programacao": 0}, 400, "QUANTIDADE_INVALIDA", nil},
			{"status fora do domínio", "OP-0003", map[string]any{"status": "pausada"}, 400, "STATUS_INVALIDO", nil},
			{"não encontrada", "OP-9999", map[string]any{"prioridade": "alta"}, 404, "ORDEM_NAO_ENCONTRADA", nil},
			{"ordem concluída", "OP-0007", map[string]any{"prioridade": "alta"}, 422, "ORDEM_ENCERRADA", nil},
			{"ordem cancelada", "OP-0009", map[string]any{"status": "planejada"}, 422, "ORDEM_ENCERRADA", nil},
			{"transição inválida", "OP-0003", map[string]any{"status": "concluida"}, 422, "TRANSICAO_DE_STATUS_INVALIDA", []string{"status"}},
			{"fim antes do início", "OP-0003", map[string]any{"data_fim_prevista": "2026-11-01"}, 422, "DATAS_INVALIDAS", []string{"data_fim_prevista"}},
			{"linha inexistente", "OP-0003", map[string]any{"linha": "L9"}, 422, "LINHA_INEXISTENTE", []string{"linha"}},
		}
		for _, c := range casos {
			t.Run(c.nome, func(t *testing.T) {
				e := a.patch("/ordens-producao/"+c.numero, c.corpo).exigirErro(c.status, c.codigo)
				if c.detalhe != nil {
					igualSlice(t, "detalhes", e.campos(), c.detalhe)
				}
			})
		}

		// Nenhuma tentativa com erro alterou a OP-0003.
		var o ordemResp
		a.get("/ordens-producao/OP-0003").exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "status", o.Status, "planejada")
		igual(t, "prioridade", o.Prioridade, "baixa")
		igual(t, "linha", o.Linha, "L1")
		igual(t, "data_fim_prevista", o.DataFimPrevista, "2026-12-04")
	})
}

func TestIntegracaoApontamentos_Listar(t *testing.T) {
	a := novoAmbiente(t)

	r := a.get("/ordens-producao/OP-0001/apontamentos").exigirStatus(http.StatusOK)
	for _, obj := range r.lista() {
		exigirChaves(t, "apontamento", obj, "id", "ordem", "data", "quantidade_produzida", "quantidade_refugada")
	}
	var aps []apontamentoResp
	r.decodificar(&aps)
	igualSlice(t, "apontamentos OP-0001", aps, []apontamentoResp{
		{1, "OP-0001", "2026-11-04", 10, 0},
		{2, "OP-0001", "2026-11-06", 9, 0},
		{3, "OP-0001", "2026-11-10", 9, 0},
	})

	t.Run("ordem sem apontamentos devolve lista vazia", func(t *testing.T) {
		r := a.get("/ordens-producao/OP-0003/apontamentos").exigirStatus(http.StatusOK)
		igual(t, "corpo", string(r.Corpo), "[]")
	})

	t.Run("ordem não encontrada", func(t *testing.T) {
		a.get("/ordens-producao/OP-9999/apontamentos").exigirErro(http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
	})
}

func TestIntegracaoApontamentos_Registrar(t *testing.T) {
	t.Run("primeiro apontamento coloca em produção", func(t *testing.T) {
		a := novoAmbiente(t)
		r := a.post("/ordens-producao/OP-0002/apontamentos", map[string]any{
			"data": "2026-11-13", "quantidade_produzida": 5, "quantidade_refugada": 1,
		}).exigirStatus(http.StatusCreated)
		exigirChaves(t, "ordem", r.objeto(), camposOrdem...)
		var o ordemResp
		r.decodificar(&o)
		igual(t, "status", o.Status, "em_producao")
		igual(t, "quantidade_produzida", o.QuantidadeProduzida, 5)
		igual(t, "quantidade_refugada", o.QuantidadeRefugada, 1) // refugo não conta como produzido
		igual(t, "quantidade_restante", o.QuantidadeRestante, 25)
		igual(t, "percentual_produzido", o.PercentualProduzido, 16)
		ptrIgual(t, "data_conclusao", o.DataConclusao, nil)

		var aps []apontamentoResp
		a.get("/ordens-producao/OP-0002/apontamentos").exigirStatus(http.StatusOK).decodificar(&aps)
		igualSlice(t, "apontamentos", aps, []apontamentoResp{{10, "OP-0002", "2026-11-13", 5, 1}})

		// Qtd. a produzir do PED-1005 cai de 30 para 25 (153 → 148 no total).
		var d dashboardResp
		a.get("/dashboard").exigirStatus(http.StatusOK).decodificar(&d)
		igual(t, "unidades_a_produzir", d.Kpis.UnidadesAProduzir, 148)
		igual(t, "ordens_em_andamento", d.Kpis.OrdensEmAndamento, 3)
	})

	t.Run("refugada omitida vale zero", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.post("/ordens-producao/OP-0004/apontamentos", map[string]any{
			"data": "2026-11-11", "quantidade_produzida": 2,
		}).exigirStatus(http.StatusCreated).decodificar(&o)
		igual(t, "quantidade_produzida", o.QuantidadeProduzida, 6)
		igual(t, "quantidade_refugada", o.QuantidadeRefugada, 0)
	})

	t.Run("completar a quantidade conclui a ordem e renumera a linha", func(t *testing.T) {
		a := novoAmbiente(t)
		var o ordemResp
		a.post("/ordens-producao/OP-0001/apontamentos", map[string]any{
			"data": "2026-11-12", "quantidade_produzida": 12,
		}).exigirStatus(http.StatusCreated).decodificar(&o)
		igual(t, "status", o.Status, "concluida")
		ptrIgual(t, "data_conclusao = data do apontamento", o.DataConclusao, ptr("2026-11-12"))
		igual(t, "quantidade_restante", o.QuantidadeRestante, 0)
		igual(t, "percentual_produzido", o.PercentualProduzido, 100)

		var l1 []ordemResp
		a.get("/ordens-producao?linha=L1&status=planejada,liberada,em_producao").exigirStatus(http.StatusOK).decodificar(&l1)
		igualSlice(t, "fila L1", numeros(l1), []string{"OP-0002", "OP-0003"})
		igual(t, "OP-0002 seq", l1[0].SequenciaProgramacao, 1)
		igual(t, "OP-0003 seq", l1[1].SequenciaProgramacao, 2)

		var linha linhaDetalheResp
		a.get("/linhas-producao/L1").exigirStatus(http.StatusOK).decodificar(&linha)
		igual(t, "L1 ordens_ativas", linha.OrdensAtivas, 2)
		igual(t, "L1 unidades_restantes", linha.UnidadesRestantes, 90)
	})

	t.Run("erros", func(t *testing.T) {
		a := novoAmbiente(t)
		casos := []struct {
			nome    string
			numero  string
			corpo   any
			status  int
			codigo  string
			detalhe []string
		}{
			{"JSON malformado", "OP-0001", `{"data":`, 400, "JSON_INVALIDO", nil},
			{"campos ausentes", "OP-0001", map[string]any{}, 400, "CAMPOS_INVALIDOS", []string{"data", "quantidade_produzida"}},
			{"data inválida", "OP-0001", map[string]any{"data": "ontem", "quantidade_produzida": 1}, 400, "CAMPOS_INVALIDOS", []string{"data"}},
			{"produzida zero", "OP-0001", map[string]any{"data": "2026-11-11", "quantidade_produzida": 0}, 400, "QUANTIDADE_INVALIDA", []string{"quantidade_produzida"}},
			{"refugada negativa", "OP-0001", map[string]any{"data": "2026-11-11", "quantidade_produzida": 1, "quantidade_refugada": -1}, 400, "QUANTIDADE_INVALIDA", []string{"quantidade_refugada"}},
			{"ordem não encontrada", "OP-9999", map[string]any{"data": "2026-11-11", "quantidade_produzida": 1}, 404, "ORDEM_NAO_ENCONTRADA", nil},
			{"excede o restante", "OP-0001", map[string]any{"data": "2026-11-11", "quantidade_produzida": 13}, 422, "QUANTIDADE_EXCEDE_RESTANTE", []string{"quantidade_produzida"}},
			{"ordem concluída", "OP-0007", map[string]any{"data": "2026-11-11", "quantidade_produzida": 1}, 422, "ORDEM_ENCERRADA", nil},
			{"ordem cancelada", "OP-0009", map[string]any{"data": "2026-11-11", "quantidade_produzida": 1}, 422, "ORDEM_ENCERRADA", nil},
		}
		for _, c := range casos {
			t.Run(c.nome, func(t *testing.T) {
				e := a.post("/ordens-producao/"+c.numero+"/apontamentos", c.corpo).exigirErro(c.status, c.codigo)
				if c.detalhe != nil {
					igualSlice(t, "detalhes", e.campos(), c.detalhe)
				}
			})
		}

		// Nenhum apontamento foi gravado e a OP-0001 não mudou.
		var aps []apontamentoResp
		a.get("/ordens-producao/OP-0001/apontamentos").exigirStatus(http.StatusOK).decodificar(&aps)
		igual(t, "apontamentos OP-0001", len(aps), 3)
		var o ordemResp
		a.get("/ordens-producao/OP-0001").exigirStatus(http.StatusOK).decodificar(&o)
		igual(t, "quantidade_produzida", o.QuantidadeProduzida, 28)
	})
}
