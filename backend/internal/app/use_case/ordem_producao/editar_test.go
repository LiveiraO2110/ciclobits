package usecase

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
)

func TestEditarOrdemCamposSimples(t *testing.T) {
	a := novoAmbiente()
	inicio, fim := testutil.Data("2026-11-19"), testutil.Data("2026-11-19")

	o, err := a.editar().Editar("OP-0002", AlteracaoOrdem{
		Prioridade:          testutil.Ptr(model.PrioridadeBaixa),
		DataInicioPrevista:  &inicio,
		DataFimPrevista:     &fim,
		ObservacaoInformada: true,
		Observacao:          testutil.Ptr("cliente pediu adiantamento"),
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	g := a.ordens["OP-0002"]
	if g.Prioridade != model.PrioridadeBaixa || !g.DataInicioPrevista.Equal(inicio) || !g.DataFimPrevista.Equal(fim) || *g.Observacao != "cliente pediu adiantamento" {
		t.Fatalf("ordem gravada errada: %+v", g)
	}
	if g.SequenciaProgramacao != 2 || g.LinhaCodigo != "L1" {
		t.Fatalf("sem mudança de linha/sequência a posição deve ser mantida: %+v", g)
	}
	// Folga recalculada: entrega 20/11 − fim 19/11.
	if o.DiasDeFolga == nil || *o.DiasDeFolga != 1 {
		t.Fatalf("DiasDeFolga = %v, esperado 1", o.DiasDeFolga)
	}
}

func TestEditarOrdemObservacao(t *testing.T) {
	t.Run("null limpa", func(t *testing.T) {
		a := novoAmbiente()
		op := a.ordens["OP-0002"]
		op.Observacao = testutil.Ptr("antiga")
		a.ordens["OP-0002"] = op
		if _, err := a.editar().Editar("OP-0002", AlteracaoOrdem{ObservacaoInformada: true}); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if a.ordens["OP-0002"].Observacao != nil {
			t.Fatal("observação deveria ser limpa")
		}
	})
	t.Run("ausente mantém", func(t *testing.T) {
		a := novoAmbiente()
		op := a.ordens["OP-0002"]
		op.Observacao = testutil.Ptr("antiga")
		a.ordens["OP-0002"] = op
		if _, err := a.editar().Editar("OP-0002", AlteracaoOrdem{Prioridade: testutil.Ptr(model.PrioridadeAlta)}); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if o := a.ordens["OP-0002"].Observacao; o == nil || *o != "antiga" {
			t.Fatalf("observação deveria ser mantida, veio %v", o)
		}
	})
}

func TestEditarOrdemSequencia(t *testing.T) {
	a := novoAmbiente()
	// L1: OP-0001 (1), OP-0002 (2). Move a OP-0002 para a frente.
	o, err := a.editar().Editar("OP-0002", AlteracaoOrdem{SequenciaProgramacao: testutil.Ptr(1)})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got := a.sequencias("OP-0001", "OP-0002"); !reflect.DeepEqual(got, map[string]int16{"OP-0001": 2, "OP-0002": 1}) {
		t.Fatalf("sequências = %v", got)
	}
	if o.SequenciaProgramacao != 1 {
		t.Fatalf("ordem retornada com sequência %d", o.SequenciaProgramacao)
	}
}

func TestEditarOrdemSequenciaAlemDoFimVaiParaOFim(t *testing.T) {
	a := novoAmbiente()
	if _, err := a.editar().Editar("OP-0001", AlteracaoOrdem{SequenciaProgramacao: testutil.Ptr(99)}); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got := a.sequencias("OP-0001", "OP-0002"); !reflect.DeepEqual(got, map[string]int16{"OP-0001": 2, "OP-0002": 1}) {
		t.Fatalf("sequências = %v", got)
	}
}

func TestEditarOrdemMudaDeLinha(t *testing.T) {
	a := novoAmbiente()
	// OP-0001 sai da L1 (onde era a 1ª) e vai para o fim da L2 (que tem OP-0003).
	if _, err := a.editar().Editar("OP-0001", AlteracaoOrdem{Linha: testutil.Ptr("L2")}); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if a.ordens["OP-0001"].LinhaCodigo != "L2" {
		t.Fatal("linha não foi alterada")
	}
	esperado := map[string]int16{"OP-0001": 2, "OP-0002": 1, "OP-0003": 1}
	if got := a.sequencias("OP-0001", "OP-0002", "OP-0003"); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("sequências = %v, esperado %v", got, esperado)
	}
	if !reflect.DeepEqual(a.consultasLinha, []string{"L2", "L1"}) {
		t.Fatalf("deveria reordenar a linha nova e a antiga, consultou %v", a.consultasLinha)
	}
}

func TestEditarOrdemMudaDeLinhaComSequencia(t *testing.T) {
	a := novoAmbiente()
	if _, err := a.editar().Editar("OP-0001", AlteracaoOrdem{Linha: testutil.Ptr("L2"), SequenciaProgramacao: testutil.Ptr(1)}); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	esperado := map[string]int16{"OP-0001": 1, "OP-0002": 1, "OP-0003": 2}
	if got := a.sequencias("OP-0001", "OP-0002", "OP-0003"); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("sequências = %v, esperado %v", got, esperado)
	}
}

func TestEditarOrdemStatus(t *testing.T) {
	t.Setenv("DATA_REFERENCIA", "2026-11-11")

	t.Run("transição permitida", func(t *testing.T) {
		a := novoAmbiente()
		if _, err := a.editar().Editar("OP-0002", AlteracaoOrdem{Status: testutil.Ptr(model.OrdemProducaoLiberada)}); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if a.ordens["OP-0002"].Status != model.OrdemProducaoLiberada || a.ordens["OP-0002"].DataConclusao != nil {
			t.Fatalf("status errado: %+v", a.ordens["OP-0002"])
		}
	})

	t.Run("concluir preenche data_conclusao com a referência", func(t *testing.T) {
		a := novoAmbiente()
		o, err := a.editar().Editar("OP-0001", AlteracaoOrdem{Status: testutil.Ptr(model.OrdemProducaoConcluida)})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		g := a.ordens["OP-0001"]
		if g.Status != model.OrdemProducaoConcluida || g.DataConclusao == nil || !g.DataConclusao.Equal(testutil.Referencia) {
			t.Fatalf("conclusão errada: %+v", g)
		}
		if o.Atrasada {
			t.Fatal("ordem concluída não pode estar atrasada")
		}
		// Sai da fila: OP-0002 passa a ser a primeira.
		if a.ordens["OP-0002"].SequenciaProgramacao != 1 {
			t.Fatalf("OP-0002 deveria ir para a posição 1, está em %d", a.ordens["OP-0002"].SequenciaProgramacao)
		}
	})

	t.Run("cancelar tira da fila", func(t *testing.T) {
		a := novoAmbiente()
		if _, err := a.editar().Editar("OP-0001", AlteracaoOrdem{Status: testutil.Ptr(model.OrdemProducaoCancelada)}); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if a.ordens["OP-0001"].Status != model.OrdemProducaoCancelada || a.ordens["OP-0002"].SequenciaProgramacao != 1 {
			t.Fatalf("cancelamento errado: %+v", a.ordens)
		}
	})

	t.Run("mesmo status não é transição", func(t *testing.T) {
		a := novoAmbiente()
		if _, err := a.editar().Editar("OP-0002", AlteracaoOrdem{Status: testutil.Ptr(model.OrdemProducaoPlanejada)}); err != nil {
			t.Fatalf("manter o status atual deveria ser aceito: %v", err)
		}
	})

	t.Run("transição não permitida", func(t *testing.T) {
		a := novoAmbiente()
		_, err := a.editar().Editar("OP-0002", AlteracaoOrdem{Status: testutil.Ptr(model.OrdemProducaoConcluida)})
		e := testutil.ExigirErro(t, err, http.StatusUnprocessableEntity, "TRANSICAO_DE_STATUS_INVALIDA")
		testutil.ExigirCampoNoDetalhe(t, e, "status")
	})
}

func TestEditarOrdemValidacoes(t *testing.T) {
	ontem := testutil.Data("2026-11-01")
	casos := []struct {
		nome   string
		numero string
		alt    AlteracaoOrdem
		status int
		codigo string
	}{
		{"ordem inexistente", "OP-9999", AlteracaoOrdem{}, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA"},
		{"prioridade inválida", "OP-0002", AlteracaoOrdem{Prioridade: testutil.Ptr("urgente")}, http.StatusBadRequest, "PRIORIDADE_INVALIDA"},
		{"sequência zero", "OP-0002", AlteracaoOrdem{SequenciaProgramacao: testutil.Ptr(0)}, http.StatusBadRequest, "QUANTIDADE_INVALIDA"},
		{"status fora do domínio", "OP-0002", AlteracaoOrdem{Status: testutil.Ptr("atrasada")}, http.StatusBadRequest, "STATUS_INVALIDO"},
		{"ordem concluída", "OP-0004", AlteracaoOrdem{Prioridade: testutil.Ptr(model.PrioridadeAlta)}, http.StatusUnprocessableEntity, "ORDEM_ENCERRADA"},
		{"fim antes do início", "OP-0002", AlteracaoOrdem{DataFimPrevista: &ontem}, http.StatusUnprocessableEntity, "DATAS_INVALIDAS"},
		{"linha inexistente", "OP-0002", AlteracaoOrdem{Linha: testutil.Ptr("L9")}, http.StatusUnprocessableEntity, "LINHA_INEXISTENTE"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente()
			_, err := a.editar().Editar(c.numero, c.alt)
			testutil.ExigirErro(t, err, c.status, c.codigo)
			if len(a.ordemRepo.Salvas) != 0 {
				t.Fatal("não deveria gravar")
			}
		})
	}
}

// Domínio (400) é validado antes de "ordem encerrada" (422).
func TestEditarOrdemEncerradaComCampoInvalidoRetorna400(t *testing.T) {
	a := novoAmbiente()
	_, err := a.editar().Editar("OP-0004", AlteracaoOrdem{Prioridade: testutil.Ptr("x")})
	testutil.ExigirErro(t, err, http.StatusBadRequest, "PRIORIDADE_INVALIDA")
}

func TestEditarOrdemErrosDosRepositorios(t *testing.T) {
	casos := map[string]struct {
		alt     AlteracaoOrdem
		quebrar func(*ambiente)
	}{
		"buscar ordem": {AlteracaoOrdem{}, func(a *ambiente) {
			a.ordemRepo.BuscarPorNumeroFn = func(string) (model.OrdemProducao, error) { return model.OrdemProducao{}, errBanco }
		}},
		"linha": {AlteracaoOrdem{Linha: testutil.Ptr("L2")}, func(a *ambiente) {
			a.linhaRepo.BuscarPorCodigoFn = func(string) (model.LinhaProducao, error) { return model.LinhaProducao{}, errBanco }
		}},
		"abertas da linha nova": {AlteracaoOrdem{}, func(a *ambiente) {
			a.ordemRepo.ListarAbertasDaLinhaFn = func(string) ([]model.OrdemProducao, error) { return nil, errBanco }
		}},
		"abertas da linha antiga": {AlteracaoOrdem{Linha: testutil.Ptr("L2")}, func(a *ambiente) {
			original := a.ordemRepo.ListarAbertasDaLinhaFn
			a.ordemRepo.ListarAbertasDaLinhaFn = func(l string) ([]model.OrdemProducao, error) {
				if l == "L1" {
					return nil, errBanco
				}
				return original(l)
			}
		}},
		"salvar": {AlteracaoOrdem{}, func(a *ambiente) {
			a.ordemRepo.SalvarVariasFn = func([]model.OrdemProducao) error { return errBanco }
		}},
		"cenário": {AlteracaoOrdem{}, func(a *ambiente) { a.cenarioErr = errBanco }},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente()
			c.quebrar(a)
			if _, err := a.editar().Editar("OP-0001", c.alt); !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}

// --- resequenciar --- //

func TestResequenciar(t *testing.T) {
	fila := func(seqs map[string]int16) []model.OrdemProducao {
		var r []model.OrdemProducao
		for _, n := range []string{"A", "B", "C", "D"} {
			if s, ok := seqs[n]; ok {
				r = append(r, model.OrdemProducao{Numero: n, SequenciaProgramacao: s, Status: model.OrdemProducaoPlanejada})
			}
		}
		return r
	}
	numeros := func(os []model.OrdemProducao) map[string]int16 {
		r := map[string]int16{}
		for _, o := range os {
			r[o.Numero] = o.SequenciaProgramacao
		}
		return r
	}

	casos := []struct {
		nome      string
		abertas   map[string]int16
		ordem     model.OrdemProducao
		posicao   int
		seqOrdem  int16
		alteradas map[string]int16
	}{
		{
			"insere no início",
			map[string]int16{"A": 1, "B": 2},
			model.OrdemProducao{Numero: "X", Status: model.OrdemProducaoPlanejada},
			1, 1,
			map[string]int16{"A": 2, "B": 3},
		},
		{
			"posição acima do tamanho vai para o fim",
			map[string]int16{"A": 1, "B": 2},
			model.OrdemProducao{Numero: "X", Status: model.OrdemProducaoPlanejada},
			50, 3,
			map[string]int16{},
		},
		{
			"posição zero mantém a posição relativa atual",
			map[string]int16{"A": 1, "B": 2, "C": 3},
			model.OrdemProducao{Numero: "B", SequenciaProgramacao: 2, Status: model.OrdemProducaoLiberada},
			0, 2,
			map[string]int16{},
		},
		{
			"fecha buracos",
			map[string]int16{"A": 3, "B": 7},
			model.OrdemProducao{Numero: "B", SequenciaProgramacao: 7, Status: model.OrdemProducaoPlanejada},
			0, 2,
			map[string]int16{"A": 1},
		},
		{
			"ordem encerrada sai da fila",
			map[string]int16{"A": 1, "B": 2, "C": 3},
			model.OrdemProducao{Numero: "A", SequenciaProgramacao: 1, Status: model.OrdemProducaoConcluida},
			0, 1, // a sequência da ordem encerrada não é alterada
			map[string]int16{"B": 1, "C": 2},
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ordem := c.ordem
			alteradas := resequenciar(fila(c.abertas), &ordem, c.posicao)
			if ordem.SequenciaProgramacao != c.seqOrdem {
				t.Errorf("sequência da ordem = %d, esperado %d", ordem.SequenciaProgramacao, c.seqOrdem)
			}
			if got := numeros(alteradas); !reflect.DeepEqual(got, c.alteradas) {
				t.Errorf("alteradas = %v, esperado %v", got, c.alteradas)
			}
		})
	}
}
