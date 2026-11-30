package entity

import "time"

type OrdemProducaoEntity struct {
	Numero               string
	LinhaProducao        LinhaProducaoEntity
	Produto              ProdutoEntity
	Pedido               *PedidoEntity // nil = ordem para estoque
	Prioridade           string
	SequenciaProgramacao int16
	QuantidadePlanejada  int16
	QuantidadeProduzida  int16
	QuantidadeRefugada   int16
	DataEmissao          time.Time
	DataInicioPrevista   time.Time
	DataFimPrevista      time.Time
	DataConclusao        *time.Time
	Status               string
	Observacao           *string

	// Campos calculados pelo use case (não persistidos).
	Atrasada      bool
	DiasDeFolga   *int    // nil = ordem sem pedido
	AvisoMaterial *string // nil = sem falta de material
}
