package regras

import (
	"ciclobits/internal/app/entity"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Necessidade = qtd. a produzir × quantidade × (1 + perda_percentual / 100).
func Necessidade(quantidadeProduzir float64, c entity.ComponenteEntity) float64 {
	perda := 0.0
	if c.PerdaPercentual != nil {
		perda = *c.PerdaPercentual
	}
	return Arredondar(quantidadeProduzir * c.Quantidade * (1 + perda/100))
}

// SaldoLivre = quantidade_disponivel − quantidade_reservada.
func SaldoLivre(e entity.EstoqueEntity) float64 {
	return Arredondar(e.QuantidadeDisponivel - e.QuantidadeReservada)
}

// SituacaoMaterial compara a necessidade com o saldo livre e o estoque mínimo.
func SituacaoMaterial(necessario, saldoLivre, estoqueMinimo float64) string {
	switch {
	case saldoLivre < necessario:
		return entity.SituacaoFalta
	case saldoLivre-necessario < estoqueMinimo:
		return entity.SituacaoAbaixoDoMinimo
	default:
		return entity.SituacaoSuficiente
	}
}

// Arredondar evita ruído de ponto flutuante (ex.: 25.500000000000004) nas respostas.
func Arredondar(v float64) float64 {
	return math.Round(v*1000) / 1000
}

// FormatarQuantidade formata a quantidade com a unidade, ex.: "6 un", "2.5 l".
func FormatarQuantidade(qtd float64, unidade string) string {
	return fmt.Sprintf("%s %s", strconv.FormatFloat(qtd, 'f', -1, 64), strings.ToLower(unidade))
}
