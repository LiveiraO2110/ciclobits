package dto

// SimulacaoRequest é o corpo de POST /produtos/{codigo}/simulacao.
type SimulacaoRequest struct {
	Quantidade *int `json:"quantidade"`
}

// SimulacaoDTO corresponde ao schema Simulacao.
type SimulacaoDTO struct {
	Produto          string                  `json:"produto"`
	Quantidade       int                     `json:"quantidade"`
	LoteMinimo       int16                   `json:"lote_minimo"`
	AbaixoLoteMinimo bool                    `json:"abaixo_lote_minimo"`
	SemFaltas        bool                    `json:"sem_faltas"`
	Componentes      []ComponenteSimuladoDTO `json:"componentes"`
}

// ComponenteSimuladoDTO corresponde ao schema ComponenteSimulado.
type ComponenteSimuladoDTO struct {
	Material             string   `json:"material"`
	Descricao            string   `json:"descricao"`
	UnidadeMedida        string   `json:"unidade_medida"`
	QuantidadePorUnidade float64  `json:"quantidade_por_unidade"`
	PerdaPercentual      *float64 `json:"perda_percentual"`
	Necessario           float64  `json:"necessario"`
	SaldoLivre           float64  `json:"saldo_livre"`
	Situacao             string   `json:"situacao"`
}
