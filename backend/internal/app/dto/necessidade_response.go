package dto

// NecessidadesRequest é o corpo de POST /necessidades/calcular.
type NecessidadesRequest struct {
	Pedidos []string `json:"pedidos"`
}

// NecessidadesDTO corresponde ao schema Necessidades.
type NecessidadesDTO struct {
	Resumo    ResumoNecessidadesDTO   `json:"resumo"`
	Pedidos   []PedidoNecessidadeDTO  `json:"pedidos"`
	Materiais []MaterialNecessarioDTO `json:"materiais"`
}

type ResumoNecessidadesDTO struct {
	ItensCalculados   int `json:"itens_calculados"`
	ItensEmFalta      int `json:"itens_em_falta"`
	PedidosAtendiveis int `json:"pedidos_atendiveis"`
	PedidosTotal      int `json:"pedidos_total"`
}

// PedidoNecessidadeDTO corresponde ao schema PedidoNecessidade.
type PedidoNecessidadeDTO struct {
	Numero              string               `json:"numero"`
	Cliente             string               `json:"cliente"`
	Produto             string               `json:"produto"`
	QuantidadeAProduzir int                  `json:"quantidade_a_produzir"`
	DataEntrega         string               `json:"data_entrega"`
	Situacao            string               `json:"situacao"`
	MateriaisEmFalta    []MaterialEmFaltaDTO `json:"materiais_em_falta"`
}

type MaterialEmFaltaDTO struct {
	Material string  `json:"material"`
	Falta    float64 `json:"falta"`
}

// MaterialNecessarioDTO corresponde ao schema MaterialNecessario.
type MaterialNecessarioDTO struct {
	Codigo        string  `json:"codigo"`
	Descricao     string  `json:"descricao"`
	UnidadeMedida string  `json:"unidade_medida"`
	Necessario    float64 `json:"necessario"`
	SaldoLivre    float64 `json:"saldo_livre"`
	Saldo         float64 `json:"saldo"`
	Situacao      string  `json:"situacao"`
}
