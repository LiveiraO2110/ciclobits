package entity

// Valores de SituacaoPedidoMaterial.
const (
	MateriaisAtendivel     = "atendivel"
	MateriaisFaltaMaterial = "falta_material"
)

// ResumoOrdemEntity é o resumo de uma ordem vinculada ao pedido (schema ResumoOrdem).
type ResumoOrdemEntity struct {
	Numero   string
	Status   string
	Atrasada bool
}

// PedidoDetalheEntity é o pedido com os campos calculados (schema PedidoDetalhe).
type PedidoDetalheEntity struct {
	PedidoEntity
	QuantidadeProduzida int
	QuantidadeAProduzir int
	DiasParaEntrega     int
	Materiais           *string // nil para pedidos atendidos/cancelados
	Ordens              []ResumoOrdemEntity
}
