package dto

// EntradaEstoqueRequest é o corpo de POST /estoque/{material}/entrada.
type EntradaEstoqueRequest struct {
	Quantidade *float64 `json:"quantidade"`
}
