package dto

type EstruturaProdutoDTO struct {
	Produto          ProdutoDTO      `json:"produto"`
	TotalComponentes int             `json:"total_componentes"`
	Componentes      []ComponenteDTO `json:"componentes"`
}

// ComponenteDTO corresponde ao schema ComponenteEstrutura.
type ComponenteDTO struct {
	Material        string   `json:"material"`
	Descricao       string   `json:"descricao"`
	UnidadeMedida   string   `json:"unidade_medida"`
	Quantidade      float64  `json:"quantidade"`
	PerdaPercentual *float64 `json:"perda_percentual"`
	TotalPara1Un    float64  `json:"total_para_1_un"`
	SaldoLivre      float64  `json:"saldo_livre"`
	TambemUsadoEm   []string `json:"tambem_usado_em"`
}
