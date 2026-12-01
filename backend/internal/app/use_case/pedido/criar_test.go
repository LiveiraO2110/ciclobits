package usecase

import (
	"errors"
	"math"
	"net/http"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
)

func novoPedidoValido() NovoPedido {
	return NovoPedido{
		Cliente:     "Loja Nova",
		Produto:     "P001",
		Quantidade:  4,
		DataPedido:  testutil.Data("2026-11-11"),
		DataEntrega: testutil.Data("2026-11-30"),
		Prioridade:  model.PrioridadeAlta,
	}
}

func TestCriarPedido(t *testing.T) {
	a := novoAmbiente()
	p, err := a.criar().Criar(novoPedidoValido())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if len(a.repo.Criados) != 1 {
		t.Fatalf("esperava 1 pedido gravado, veio %d", len(a.repo.Criados))
	}
	m := a.repo.Criados[0]
	if m.Numero != "PED-0004" || m.Cliente != "Loja Nova" || m.ProdutoCodigo != "P001" || m.Quantidade != 4 ||
		m.Prioridade != "alta" || m.Status != model.PedidoAceito ||
		!m.DataPedido.Equal(testutil.Data("2026-11-11")) || !m.DataEntrega.Equal(testutil.Data("2026-11-30")) {
		t.Fatalf("pedido gravado errado: %+v", m)
	}

	// Retorno com os campos calculados: entrega 30/11 é a última, então
	// o saldo de M001 já foi consumido por PV-002 e PV-001 → falta material.
	if p.Numero != "PED-0004" || p.Produto.Descricao != "Bicicleta Urbana" || p.QuantidadeProduzida != 0 ||
		p.QuantidadeAProduzir != 4 || p.DiasParaEntrega != 19 || len(p.Ordens) != 0 || p.Ordens == nil {
		t.Fatalf("pedido retornado errado: %+v", p)
	}
	if p.Materiais == nil || *p.Materiais != entity.MateriaisFaltaMaterial {
		t.Fatalf("materiais = %v, esperado falta_material", deref(p.Materiais))
	}
}

func TestCriarPedidoAtendivel(t *testing.T) {
	a := novoAmbiente()
	novo := novoPedidoValido()
	novo.Quantidade = 1
	novo.DataEntrega = testutil.Data("2026-11-12") // reserva antes de todos
	p, err := a.criar().Criar(novo)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if p.Materiais == nil || *p.Materiais != entity.MateriaisAtendivel {
		t.Fatalf("materiais = %v, esperado atendivel", deref(p.Materiais))
	}
}

func TestCriarPedidoStatus(t *testing.T) {
	t.Run("aceito explícito", func(t *testing.T) {
		a := novoAmbiente()
		novo := novoPedidoValido()
		novo.Status = testutil.Ptr("aceito")
		p, err := a.criar().Criar(novo)
		if err != nil || p.Status != model.PedidoAceito {
			t.Fatalf("esperava aceito, veio %q / %v", p.Status, err)
		}
	})
	for _, s := range []string{"pendente", "em_producao", "atendido", "cancelado"} {
		t.Run(s, func(t *testing.T) {
			a := novoAmbiente()
			novo := novoPedidoValido()
			novo.Status = testutil.Ptr(s)
			_, err := a.criar().Criar(novo)
			e := testutil.ExigirErro(t, err, http.StatusUnprocessableEntity, "PEDIDO_STATUS_INICIAL_INVALIDO")
			testutil.ExigirCampoNoDetalhe(t, e, "status")
			if len(a.repo.Criados) != 0 {
				t.Fatal("não deveria gravar")
			}
		})
	}
}

func TestCriarPedidoNumero(t *testing.T) {
	t.Run("informado e livre", func(t *testing.T) {
		a := novoAmbiente()
		novo := novoPedidoValido()
		novo.Numero = testutil.Ptr("PED-0100")
		p, err := a.criar().Criar(novo)
		if err != nil || p.Numero != "PED-0100" {
			t.Fatalf("esperava PED-0100, veio %q / %v", p.Numero, err)
		}
	})
	t.Run("vazio gera o próximo", func(t *testing.T) {
		a := novoAmbiente()
		novo := novoPedidoValido()
		novo.Numero = testutil.Ptr("")
		p, err := a.criar().Criar(novo)
		if err != nil || p.Numero != "PED-0004" {
			t.Fatalf("esperava PED-0004, veio %q / %v", p.Numero, err)
		}
	})
	t.Run("duplicado", func(t *testing.T) {
		a := novoAmbiente()
		novo := novoPedidoValido()
		novo.Numero = testutil.Ptr("PV-001")
		_, err := a.criar().Criar(novo)
		testutil.ExigirErro(t, err, http.StatusConflict, "NUMERO_DUPLICADO")
		if len(a.repo.Criados) != 0 {
			t.Fatal("não deveria gravar")
		}
	})
}

func TestCriarPedidoValidacoes(t *testing.T) {
	casos := []struct {
		nome    string
		ajustar func(*NovoPedido, *ambiente)
		status  int
		codigo  string
		campo   string
	}{
		{"cliente vazio", func(n *NovoPedido, _ *ambiente) { n.Cliente = "   " }, 400, "CAMPOS_INVALIDOS", "cliente"},
		{"quantidade zero", func(n *NovoPedido, _ *ambiente) { n.Quantidade = 0 }, 400, "QUANTIDADE_INVALIDA", "quantidade"},
		{"quantidade negativa", func(n *NovoPedido, _ *ambiente) { n.Quantidade = -3 }, 400, "QUANTIDADE_INVALIDA", "quantidade"},
		{"quantidade acima de int16", func(n *NovoPedido, _ *ambiente) { n.Quantidade = math.MaxInt16 + 1 }, 400, "QUANTIDADE_INVALIDA", "quantidade"},
		{"prioridade inválida", func(n *NovoPedido, _ *ambiente) { n.Prioridade = "urgente" }, 400, "PRIORIDADE_INVALIDA", "prioridade"},
		{"status fora do domínio", func(n *NovoPedido, _ *ambiente) { n.Status = testutil.Ptr("entregue") }, 400, "STATUS_INVALIDO", "status"},
		{"produto inexistente", func(n *NovoPedido, _ *ambiente) { n.Produto = "P999" }, 422, "PRODUTO_INEXISTENTE", "produto"},
		{"produto inativo", func(_ *NovoPedido, a *ambiente) {
			p := a.produtos["P001"]
			p.Ativo = false
			a.produtos["P001"] = p
		}, 422, "PRODUTO_INATIVO", "produto"},
		{"entrega antes do pedido", func(n *NovoPedido, _ *ambiente) { n.DataEntrega = testutil.Data("2026-11-10") }, 422, "DATAS_INVALIDAS", "data_entrega"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente()
			novo := novoPedidoValido()
			c.ajustar(&novo, a)
			_, err := a.criar().Criar(novo)
			e := testutil.ExigirErro(t, err, c.status, c.codigo)
			testutil.ExigirCampoNoDetalhe(t, e, c.campo)
			if len(a.repo.Criados) != 0 {
				t.Fatal("não deveria gravar o pedido")
			}
		})
	}
}

func TestCriarPedidoLimites(t *testing.T) {
	a := novoAmbiente()
	novo := novoPedidoValido()
	novo.Quantidade = math.MaxInt16
	novo.DataEntrega = novo.DataPedido // entrega no mesmo dia é válida
	if _, err := a.criar().Criar(novo); err != nil {
		t.Fatalf("limites deveriam ser aceitos: %v", err)
	}
	if a.repo.Criados[0].Quantidade != math.MaxInt16 {
		t.Fatalf("quantidade gravada = %d", a.repo.Criados[0].Quantidade)
	}
}

func TestCriarPedidoRemoveEspacosDoCliente(t *testing.T) {
	a := novoAmbiente()
	novo := novoPedidoValido()
	novo.Cliente = "  Loja Nova  "
	if _, err := a.criar().Criar(novo); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if a.repo.Criados[0].Cliente != "Loja Nova" {
		t.Fatalf("cliente gravado = %q", a.repo.Criados[0].Cliente)
	}
}

func TestCriarPedidoErrosDosRepositorios(t *testing.T) {
	casos := map[string]func(*ambiente, *NovoPedido){
		"existe número": func(a *ambiente, n *NovoPedido) {
			n.Numero = testutil.Ptr("PED-0100")
			a.repo.ExisteNumeroFn = func(string) (bool, error) { return false, errBanco }
		},
		"próximo número": func(a *ambiente, _ *NovoPedido) {
			a.repo.ProximoNumeroFn = func() (string, error) { return "", errBanco }
		},
		"produto": func(a *ambiente, _ *NovoPedido) {
			a.produtoRepo.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, errBanco }
		},
		"gravação": func(a *ambiente, _ *NovoPedido) {
			a.repo.CriarFn = func(model.Pedido) error { return errBanco }
		},
		"cenário": func(a *ambiente, _ *NovoPedido) { a.cenarioErr = errBanco },
	}
	for nome, ajustar := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente()
			novo := novoPedidoValido()
			ajustar(a, &novo)
			if _, err := a.criar().Criar(novo); !errors.Is(err, errBanco) {
				t.Fatalf("esperava errBanco, veio %v", err)
			}
		})
	}
}
