package entity

// Situação do pedido no cálculo de necessidades (schema SituacaoPedidoMaterial).
const (
	SituacaoPedidoAtendivel     = "atendivel"
	SituacaoPedidoFaltaMaterial = "falta_material"
)

// NecessidadesEntity é o resultado (calculado, não persistido) de POST /necessidades/calcular.
type NecessidadesEntity struct {
	Resumo    ResumoNecessidadesEntity
	Pedidos   []PedidoNecessidadeEntity
	Materiais []MaterialNecessarioEntity
}

type ResumoNecessidadesEntity struct {
	ItensCalculados   int
	ItensEmFalta      int
	PedidosAtendiveis int
	PedidosTotal      int
}

type PedidoNecessidadeEntity struct {
	Pedido              PedidoEntity
	QuantidadeAProduzir int
	Situacao            string
	MateriaisEmFalta    []MaterialEmFaltaEntity
}

type MaterialEmFaltaEntity struct {
	Material MaterialEntity
	Falta    float64
}

type MaterialNecessarioEntity struct {
	Material   MaterialEntity
	Necessario float64
	SaldoLivre float64
	Saldo      float64 // saldo_livre − necessario (negativo = falta)
	Situacao   string
}
