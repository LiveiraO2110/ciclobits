package dto

// DashboardDTO corresponde ao schema Dashboard.
type DashboardDTO struct {
	DataReferencia string               `json:"data_referencia"`
	Kpis           KpisDashboardDTO     `json:"kpis"`
	Alertas        []AlertaDashboardDTO `json:"alertas"`
	CargaLinhas    []CargaLinhaDTO      `json:"carga_linhas"`
}

type KpisDashboardDTO struct {
	PedidosPendentes    int `json:"pedidos_pendentes"`
	UnidadesAProduzir   int `json:"unidades_a_produzir"`
	OrdensEmAndamento   int `json:"ordens_em_andamento"`
	OrdensAtivas        int `json:"ordens_ativas"`
	PercentualProduzido int `json:"percentual_produzido"`
	OrdensAtrasadas     int `json:"ordens_atrasadas"`
	OrdensForaDoPrazo   int `json:"ordens_fora_do_prazo"`
	MateriaisEmFalta    int `json:"materiais_em_falta"`
	PedidosAfetados     int `json:"pedidos_afetados"`
}

// AlertaDashboardDTO corresponde ao schema AlertaDashboard.
type AlertaDashboardDTO struct {
	Tipo       string `json:"tipo"`
	Mensagem   string `json:"mensagem"`
	Detalhe    string `json:"detalhe"`
	Referencia string `json:"referencia"`
}

type CargaLinhaDTO struct {
	Linha           string `json:"linha"`
	Nome            string `json:"nome"`
	CargaDias       int    `json:"carga_dias"`
	OrdensAtivas    int    `json:"ordens_ativas"`
	CapacidadeUnDia int16  `json:"capacidade_un_dia"`
}
