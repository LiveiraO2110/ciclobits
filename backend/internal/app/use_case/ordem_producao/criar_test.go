package usecase

import (
	"errors"
	"math"
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
)

func novaOrdemValida() NovaOrdem {
	return NovaOrdem{
		Produto:             "P001",
		Pedido:              testutil.Ptr("PV-001"),
		QuantidadePlanejada: 5,
		Linha:               "L2",
		Prioridade:          model.PrioridadeAlta,
		DataInicioPrevista:  testutil.Data("2026-11-20"),
		DataFimPrevista:     testutil.Data("2026-11-25"),
		Observacao:          testutil.Ptr("urgente"),
	}
}

func TestCriarOrdem(t *testing.T) {
	t.Setenv("DATA_REFERENCIA", "2026-11-11")
	a := novoAmbiente()

	o, err := a.criar().Criar(novaOrdemValida())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	// Gravação: status planejada, produzida 0, emissão = data de referência, fim da fila da linha.
	if len(a.ordemRepo.Criadas) != 1 {
		t.Fatalf("esperava 1 ordem criada, veio %d", len(a.ordemRepo.Criadas))
	}
	m := a.ordemRepo.Criadas[0]
	if m.Numero != "OP-0005" || m.Status != model.OrdemProducaoPlanejada || m.QuantidadeProduzida != 0 || m.QuantidadeRefugada != 0 {
		t.Fatalf("ordem gravada errada: %+v", m)
	}
	if !m.DataEmissao.Equal(testutil.Referencia) {
		t.Fatalf("DataEmissao = %v, esperado a data de referência", m.DataEmissao)
	}
	if m.SequenciaProgramacao != 2 { // L2 já tem OP-0003 na posição 1
		t.Fatalf("SequenciaProgramacao = %d, esperado 2", m.SequenciaProgramacao)
	}
	if m.LinhaCodigo != "L2" || m.ProdutoCodigo != "P001" || *m.PedidoNumero != "PV-001" || m.QuantidadePlanejada != 5 || *m.Observacao != "urgente" {
		t.Fatalf("campos da ordem gravada errados: %+v", m)
	}
	if len(a.ordemRepo.Salvas) != 0 {
		t.Fatal("fila sem buracos não deveria regravar outras ordens")
	}

	// Retorno: ordem recalculada pelo cenário.
	if o.Numero != "OP-0005" || o.DiasDeFolga == nil || *o.DiasDeFolga != -5 { // fim 25/11, entrega 20/11
		t.Fatalf("ordem retornada errada: %+v", o)
	}
}

func TestCriarOrdemAvancaPedidoAceito(t *testing.T) {
	casos := []struct{ antes, depois string }{
		{model.PedidoAceito, model.PedidoPendente},
		{model.PedidoPendente, model.PedidoPendente},
		{model.PedidoEmProducao, model.PedidoEmProducao},
	}
	for _, c := range casos {
		a := novoAmbiente()
		p := a.pedidos["PV-001"]
		p.Status = c.antes
		a.pedidos["PV-001"] = p
		if _, err := a.criar().Criar(novaOrdemValida()); err != nil {
			t.Fatalf("%s: erro inesperado: %v", c.antes, err)
		}
		if got := a.pedidos["PV-001"].Status; got != c.depois {
			t.Errorf("%s: pedido ficou %s, esperado %s", c.antes, got, c.depois)
		}
	}
}

func TestCriarOrdemFechaBuracosDaSequencia(t *testing.T) {
	a := novoAmbiente()
	op2 := a.ordens["OP-0002"]
	op2.SequenciaProgramacao = 5 // L1: OP-0001 (1), OP-0002 (5)
	a.ordens["OP-0002"] = op2

	nova := novaOrdemValida()
	nova.Linha = "L1"
	if _, err := a.criar().Criar(nova); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got := a.ordemRepo.Criadas[0].SequenciaProgramacao; got != 3 {
		t.Fatalf("sequência da nova ordem = %d, esperado 3", got)
	}
	if len(a.ordemRepo.Salvas) != 1 || len(a.ordemRepo.Salvas[0]) != 1 || a.ordemRepo.Salvas[0][0].Numero != "OP-0002" || a.ordemRepo.Salvas[0][0].SequenciaProgramacao != 2 {
		t.Fatalf("OP-0002 deveria ser renumerada para 2: %+v", a.ordemRepo.Salvas)
	}
}

func TestCriarOrdemNumero(t *testing.T) {
	t.Run("informado e livre", func(t *testing.T) {
		a := novoAmbiente()
		nova := novaOrdemValida()
		nova.Numero = testutil.Ptr("OP-0100")
		o, err := a.criar().Criar(nova)
		if err != nil || o.Numero != "OP-0100" {
			t.Fatalf("esperava OP-0100, veio %q / %v", o.Numero, err)
		}
	})
	t.Run("vazio gera o próximo", func(t *testing.T) {
		a := novoAmbiente()
		nova := novaOrdemValida()
		nova.Numero = testutil.Ptr("")
		o, err := a.criar().Criar(nova)
		if err != nil || o.Numero != "OP-0005" {
			t.Fatalf("esperava OP-0005, veio %q / %v", o.Numero, err)
		}
	})
	t.Run("duplicado", func(t *testing.T) {
		a := novoAmbiente()
		nova := novaOrdemValida()
		nova.Numero = testutil.Ptr("OP-0001")
		_, err := a.criar().Criar(nova)
		testutil.ExigirErro(t, err, http.StatusConflict, "NUMERO_DUPLICADO")
		if len(a.ordemRepo.Criadas) != 0 {
			t.Fatal("não deveria gravar")
		}
	})
}

func TestCriarOrdemOrdemParaEstoque(t *testing.T) {
	a := novoAmbiente()
	nova := novaOrdemValida()
	nova.Pedido = nil
	o, err := a.criar().Criar(nova)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if o.Pedido != nil || o.DiasDeFolga != nil || a.ordemRepo.Criadas[0].PedidoNumero != nil {
		t.Fatalf("ordem para estoque não deveria ter pedido: %+v", o)
	}
}

func TestCriarOrdemValidacoes(t *testing.T) {
	casos := []struct {
		nome    string
		ajustar func(*NovaOrdem, *ambiente)
		status  int
		codigo  string
		campo   string
	}{
		{"quantidade zero", func(n *NovaOrdem, _ *ambiente) { n.QuantidadePlanejada = 0 }, 400, "QUANTIDADE_INVALIDA", "quantidade_planejada"},
		{"quantidade acima de int16", func(n *NovaOrdem, _ *ambiente) { n.QuantidadePlanejada = math.MaxInt16 + 1 }, 400, "QUANTIDADE_INVALIDA", "quantidade_planejada"},
		{"prioridade inválida", func(n *NovaOrdem, _ *ambiente) { n.Prioridade = "urgente" }, 400, "PRIORIDADE_INVALIDA", "prioridade"},
		{"produto inexistente", func(n *NovaOrdem, _ *ambiente) { n.Produto = "P999" }, 422, "PRODUTO_INEXISTENTE", "produto"},
		{"produto inativo", func(_ *NovaOrdem, a *ambiente) {
			p := a.produtos["P001"]
			p.Ativo = false
			a.produtos["P001"] = p
		}, 422, "PRODUTO_INATIVO", "produto"},
		{"abaixo do lote mínimo", func(n *NovaOrdem, _ *ambiente) { n.QuantidadePlanejada = 1 }, 422, "LOTE_MINIMO_NAO_ATINGIDO", "quantidade_planejada"},
		{"linha inexistente", func(n *NovaOrdem, _ *ambiente) { n.Linha = "L9" }, 422, "LINHA_INEXISTENTE", "linha"},
		{"pedido inexistente", func(n *NovaOrdem, _ *ambiente) { n.Pedido = testutil.Ptr("PV-999") }, 422, "PEDIDO_INEXISTENTE", "pedido"},
		{"pedido de outro produto", func(_ *NovaOrdem, a *ambiente) {
			a.produtos["P002"] = model.Produto{Codigo: "P002", LoteMinimo: 1, Ativo: true}
			p := a.pedidos["PV-001"]
			p.ProdutoCodigo = "P002"
			a.pedidos["PV-001"] = p
		}, 422, "PEDIDO_DE_OUTRO_PRODUTO", "pedido"},
		{"pedido atendido", func(n *NovaOrdem, _ *ambiente) { n.Pedido = testutil.Ptr("PV-003") }, 422, "PEDIDO_ENCERRADO", "pedido"},
		{"pedido cancelado", func(_ *NovaOrdem, a *ambiente) {
			p := a.pedidos["PV-001"]
			p.Status = model.PedidoCancelado
			a.pedidos["PV-001"] = p
		}, 422, "PEDIDO_ENCERRADO", "pedido"},
		{"fim antes do início", func(n *NovaOrdem, _ *ambiente) { n.DataFimPrevista = testutil.Data("2026-11-19") }, 422, "DATAS_INVALIDAS", "data_fim_prevista"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente()
			nova := novaOrdemValida()
			c.ajustar(&nova, a)
			_, err := a.criar().Criar(nova)
			e := testutil.ExigirErro(t, err, c.status, c.codigo)
			testutil.ExigirCampoNoDetalhe(t, e, c.campo)
			if len(a.ordemRepo.Criadas) != 0 {
				t.Fatal("não deveria gravar a ordem")
			}
		})
	}
}

func TestCriarOrdemFimIgualAoInicioEhValido(t *testing.T) {
	a := novoAmbiente()
	nova := novaOrdemValida()
	nova.DataFimPrevista = nova.DataInicioPrevista
	if _, err := a.criar().Criar(nova); err != nil {
		t.Fatalf("fim igual ao início deveria ser aceito: %v", err)
	}
}

func TestCriarOrdemErrosDosRepositorios(t *testing.T) {
	casos := map[string]func(*ambiente, *NovaOrdem){
		"existe número": func(a *ambiente, n *NovaOrdem) {
			n.Numero = testutil.Ptr("OP-0100")
			a.ordemRepo.ExisteNumeroFn = func(string) (bool, error) { return false, errBanco }
		},
		"próximo número": func(a *ambiente, _ *NovaOrdem) {
			a.ordemRepo.ProximoNumeroFn = func() (string, error) { return "", errBanco }
		},
		"produto": func(a *ambiente, _ *NovaOrdem) {
			a.produtoRepo.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, errBanco }
		},
		"linha": func(a *ambiente, _ *NovaOrdem) {
			a.linhaRepo.BuscarPorCodigoFn = func(string) (model.LinhaProducao, error) { return model.LinhaProducao{}, errBanco }
		},
		"pedido": func(a *ambiente, _ *NovaOrdem) {
			a.pedidoRepo.BuscarPorNumeroFn = func(string) (model.Pedido, error) { return model.Pedido{}, errBanco }
		},
		"abertas da linha": func(a *ambiente, _ *NovaOrdem) {
			a.ordemRepo.ListarAbertasDaLinhaFn = func(string) ([]model.OrdemProducao, error) { return nil, errBanco }
		},
		"criar": func(a *ambiente, _ *NovaOrdem) {
			a.ordemRepo.CriarFn = func(model.OrdemProducao) error { return errBanco }
		},
		"salvar renumeradas": func(a *ambiente, n *NovaOrdem) {
			op2 := a.ordens["OP-0002"]
			op2.SequenciaProgramacao = 5
			a.ordens["OP-0002"] = op2
			n.Linha = "L1"
			a.ordemRepo.SalvarVariasFn = func([]model.OrdemProducao) error { return errBanco }
		},
		"cenário": func(a *ambiente, _ *NovaOrdem) { a.cenarioErr = errBanco },
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente()
			nova := novaOrdemValida()
			quebrar(a, &nova)
			if _, err := a.criar().Criar(nova); !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}
