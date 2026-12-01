// Package testutil reúne utilitários e dados de exemplo para os testes unitários.
// Não importa os pacotes de regras/use cases, para poder ser usado por qualquer um deles.
package testutil

import (
	"time"

	"ciclobits/internal/app/persistence/model"
)

// Data converte AAAA-MM-DD em time.Time (UTC); entra em pânico se o texto for inválido.
func Data(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

// Ptr devolve um ponteiro para o valor informado.
func Ptr[T any](v T) *T {
	return &v
}

// Referencia é a data de referência usada nos cenários de exemplo.
var Referencia = Data("2026-11-11")

// DadosCenario são os models que alimentam regras.MontarCenario.
type DadosCenario struct {
	Pedidos    []model.Pedido
	Ordens     []model.OrdemProducao
	Estruturas []model.EstruturaProduto
	Estoque    []model.Estoque
}

// Modelos individuais reutilizáveis.
var (
	LinhaL1 = model.LinhaProducao{Codigo: "L1", Nome: "Linha Urbana", Responsavel: "Ana", CapacidadeUnDia: 10}
	LinhaL2 = model.LinhaProducao{Codigo: "L2", Nome: "Linha Speed", Responsavel: "Bruno", CapacidadeUnDia: 4}

	ProdutoP001 = model.Produto{Codigo: "P001", Descricao: "Bicicleta Urbana", UnidadeMedida: "UN", LoteMinimo: 2, Ativo: true, LinhaCodigo: Ptr("L1")}

	MaterialM001 = model.Material{Codigo: "M001", Descricao: "Quadro alumínio", Tipo: model.TipoComponente, UnidadeMedida: "UN"}
	MaterialM002 = model.Material{Codigo: "M002", Descricao: "Tinta", Tipo: model.TipoMateriaPrima, UnidadeMedida: "L"}
)

// NovoCenarioPadrao monta um cenário pequeno, calculado à mão, com data de referência 2026-11-11:
//
//   - Estrutura P001: M001 × 1 (sem perda) e M002 × 2 (perda 10%) → 1 un e 2,2 l por bicicleta.
//   - Estoque: M001 saldo livre 8; M002 saldo livre 28 (30 − 2 reservado).
//   - PV-002 (entrega 15/11, 8 un, 3 já produzidas) → a produzir 5: reserva 5 M001 e 11 M002.
//   - PV-001 (entrega 20/11, 5 un) → a produzir 5: só restam 3 M001 → falta 2 M001; M002 ok (sobram 6).
//   - PV-003 atendido: não gera demanda.
//   - OP-0003 (para estoque, fim 30/11, 4 un) → falta 4 M001 e 2,8 M002.
//
// Ordens:
//   - OP-0001 (PV-002, L1, em_producao, 3/8, fim 10/11) → atrasada, folga 5.
//   - OP-0002 (PV-001, L1, planejada, 0/5, fim 22/11) → folga −2, aviso de falta do PV-001.
//   - OP-0003 (estoque, L2, liberada, 0/4, fim 30/11) → sem folga, aviso de falta própria.
//   - OP-0004 (PV-003, L1, concluida, 100/100, fim 01/11) → não atrasada, sem aviso.
func NovoCenarioPadrao() DadosCenario {
	pv1 := model.Pedido{Numero: "PV-001", Cliente: "Loja A", ProdutoCodigo: "P001", Produto: ProdutoP001, Quantidade: 5,
		DataPedido: Data("2026-11-01"), DataEntrega: Data("2026-11-20"), Prioridade: model.PrioridadeNormal, Status: model.PedidoPendente}
	pv2 := model.Pedido{Numero: "PV-002", Cliente: "Loja B", ProdutoCodigo: "P001", Produto: ProdutoP001, Quantidade: 8,
		DataPedido: Data("2026-11-02"), DataEntrega: Data("2026-11-15"), Prioridade: model.PrioridadeAlta, Status: model.PedidoEmProducao}
	pv3 := model.Pedido{Numero: "PV-003", Cliente: "Loja C", ProdutoCodigo: "P001", Produto: ProdutoP001, Quantidade: 100,
		DataPedido: Data("2026-10-01"), DataEntrega: Data("2026-11-10"), Prioridade: model.PrioridadeBaixa, Status: model.PedidoAtendido}

	return DadosCenario{
		// PV-001 vem antes na lista, mas PV-002 tem entrega mais próxima e reserva primeiro.
		Pedidos: []model.Pedido{pv1, pv2, pv3},
		Ordens: []model.OrdemProducao{
			{Numero: "OP-0001", LinhaCodigo: "L1", LinhaProducao: LinhaL1, ProdutoCodigo: "P001", Produto: ProdutoP001,
				PedidoNumero: Ptr("PV-002"), Pedido: &pv2, Prioridade: model.PrioridadeAlta, SequenciaProgramacao: 1,
				QuantidadePlanejada: 8, QuantidadeProduzida: 3, DataEmissao: Data("2026-11-02"),
				DataInicioPrevista: Data("2026-11-03"), DataFimPrevista: Data("2026-11-10"), Status: model.OrdemProducaoEmProducao},
			{Numero: "OP-0002", LinhaCodigo: "L1", LinhaProducao: LinhaL1, ProdutoCodigo: "P001", Produto: ProdutoP001,
				PedidoNumero: Ptr("PV-001"), Pedido: &pv1, Prioridade: model.PrioridadeNormal, SequenciaProgramacao: 2,
				QuantidadePlanejada: 5, DataEmissao: Data("2026-11-05"),
				DataInicioPrevista: Data("2026-11-18"), DataFimPrevista: Data("2026-11-22"), Status: model.OrdemProducaoPlanejada},
			{Numero: "OP-0003", LinhaCodigo: "L2", LinhaProducao: LinhaL2, ProdutoCodigo: "P001", Produto: ProdutoP001,
				Prioridade: model.PrioridadeBaixa, SequenciaProgramacao: 1,
				QuantidadePlanejada: 4, DataEmissao: Data("2026-11-05"),
				DataInicioPrevista: Data("2026-11-25"), DataFimPrevista: Data("2026-11-30"), Status: model.OrdemProducaoLiberada},
			{Numero: "OP-0004", LinhaCodigo: "L1", LinhaProducao: LinhaL1, ProdutoCodigo: "P001", Produto: ProdutoP001,
				PedidoNumero: Ptr("PV-003"), Pedido: &pv3, Prioridade: model.PrioridadeBaixa, SequenciaProgramacao: 0,
				QuantidadePlanejada: 100, QuantidadeProduzida: 100, DataEmissao: Data("2026-10-01"),
				DataInicioPrevista: Data("2026-10-05"), DataFimPrevista: Data("2026-11-01"),
				DataConclusao: Ptr(Data("2026-10-30")), Status: model.OrdemProducaoConcluida},
		},
		Estruturas: []model.EstruturaProduto{{
			ProdutoCodigo: "P001",
			Componentes: []model.Componente{
				{MaterialCodigo: "M001", Material: MaterialM001, Quantidade: 1},
				{MaterialCodigo: "M002", Material: MaterialM002, Quantidade: 2, PerdaPercentual: Ptr(10.0)},
			},
		}},
		Estoque: []model.Estoque{
			{MaterialCodigo: "M001", Material: MaterialM001, QuantidadeDisponivel: 8, EstoqueMinimo: 2},
			{MaterialCodigo: "M002", Material: MaterialM002, QuantidadeDisponivel: 30, QuantidadeReservada: 2, EstoqueMinimo: 5},
		},
	}
}
