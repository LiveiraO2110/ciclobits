package entity

const (
	SituacaoSuficiente     = "suficiente"
	SituacaoAbaixoDoMinimo = "abaixo_do_minimo"
	SituacaoFalta          = "falta"
)

// SimulacaoEntity é o resultado (calculado, não persistido) de uma simulação de produção.
type SimulacaoEntity struct {
	Produto          ProdutoEntity
	Quantidade       int
	AbaixoLoteMinimo bool
	SemFaltas        bool
	Componentes      []ComponenteSimuladoEntity
}

type ComponenteSimuladoEntity struct {
	Material             MaterialEntity
	QuantidadePorUnidade float64
	PerdaPercentual      *float64
	Necessario           float64
	SaldoLivre           float64
	Situacao             string
}
