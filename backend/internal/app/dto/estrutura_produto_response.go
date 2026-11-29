package dto

type EstruturaProdutoDTO struct {
	Produto          ProdutoDTO      `json:"produto"`
	TotalComponentes int             `json:"total_componentes"`
	Componentes      []ComponenteDTO `json:"componentes"`
}

// ComponenteDTO corresponde ao schema ComponenteEstrutura. Os campos
// saldo_livre e tambem_usado_em dependem de outras tabelas (estoque e
// estruturas de outros produtos) e ficam para o use case do endpoint.
type ComponenteDTO struct {
	Material        string   `json:"material"`
	Descricao       string   `json:"descricao"`
	UnidadeMedida   string   `json:"unidade_medida"`
	Quantidade      float64  `json:"quantidade"`
	PerdaPercentual *float64 `json:"perda_percentual"`
	TotalPara1Un    float64  `json:"total_para_1_un"`
}
