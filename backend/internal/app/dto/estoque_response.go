package dto

type EstoqueDTO struct {
	Material             string  `json:"material"`
	Descricao            string  `json:"descricao"`
	QuantidadeDisponivel float64 `json:"quantidade_disponivel"`
	QuantidadeReservada  float64 `json:"quantidade_reservada"`
	EstoqueMinimo        float64 `json:"estoque_minimo"`
	DataAtualizacao      string  `json:"data_atualizacao"`
	SaldoLivre           float64 `json:"saldo_livre"`
}
