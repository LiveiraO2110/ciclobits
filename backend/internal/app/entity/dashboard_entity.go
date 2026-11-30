package entity

import "time"

const (
	AlertaOrdemAtrasada    = "ordem_atrasada"
	AlertaOrdemForaDoPrazo = "ordem_fora_do_prazo"
	AlertaFaltaMaterial    = "falta_material"
	AlertaPedidoSemOrdem   = "pedido_sem_ordem"
)

// DashboardEntity é a visão geral do PCP (calculada, não persistida).
type DashboardEntity struct {
	DataReferencia time.Time
	Kpis           KpisDashboardEntity
	Alertas        []AlertaDashboardEntity
	CargaLinhas    []LinhaDetalheEntity
}

type KpisDashboardEntity struct {
	PedidosPendentes    int
	UnidadesAProduzir   int
	OrdensEmAndamento   int
	OrdensAtivas        int
	PercentualProduzido int
	OrdensAtrasadas     int
	OrdensForaDoPrazo   int
	MateriaisEmFalta    int
	PedidosAfetados     int
}

type AlertaDashboardEntity struct {
	Tipo       string
	Mensagem   string
	Detalhe    string
	Referencia string
}
