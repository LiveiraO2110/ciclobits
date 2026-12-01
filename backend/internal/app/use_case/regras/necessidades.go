package regras

import (
	"ciclobits/internal/app/entity"
	"time"
)

// DemandaPedido é a quantidade a produzir de um pedido considerada no cálculo de necessidades.
type DemandaPedido struct {
	Numero      string
	Produto     string // código do produto
	Quantidade  int
	DataEntrega time.Time
}

// ReservarPedidos simula a reserva isolada do saldo livre: apenas os pedidos informados
// disputam o estoque, atendendo primeiro a data de entrega mais próxima (desempate pelo número).
// O mapa de saldos do chamador não é alterado. Retorna as faltas por número do pedido.
func ReservarPedidos(
	pedidos []DemandaPedido,
	estruturas map[string][]entity.ComponenteEntity,
	saldos map[string]float64,
) map[string][]Falta {
	copia := make(map[string]float64, len(saldos))
	for k, v := range saldos {
		copia[k] = v
	}

	demandas := make([]demanda, 0, len(pedidos))
	for _, p := range pedidos {
		if p.Quantidade > 0 {
			demandas = append(demandas, demanda{chaveDemanda("pedido", p.Numero), p.Produto, p.Quantidade, p.DataEntrega})
		}
	}

	porChave := reservarMateriais(demandas, estruturas, copia)
	faltas := make(map[string][]Falta, len(porChave))
	for _, p := range pedidos {
		if f, ok := porChave[chaveDemanda("pedido", p.Numero)]; ok {
			faltas[p.Numero] = f
		}
	}
	return faltas
}
