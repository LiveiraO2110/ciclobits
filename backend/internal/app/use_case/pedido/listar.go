package usecase

import (
	"ciclobits/internal/app/entity"
	"sort"
)

// ListarPedidos lista os pedidos ordenados por data_entrega (GET /pedidos).
type ListarPedidos struct {
	cenario carregadorCenario
}

func NewListarPedidos(
	cenario carregadorCenario,
) *ListarPedidos {
	return &ListarPedidos{cenario: cenario}
}

// Listar filtra pelos status informados (vazio = todos). Status fora do domínio = 400.
func (l *ListarPedidos) Listar(status []string) ([]entity.PedidoDetalheEntity, error) {
	filtro := map[string]bool{}
	for _, s := range status {
		if !statusPedidoValido(s) {
			return nil, erroStatusInvalido(s)
		}
		filtro[s] = true
	}

	cen, err := l.cenario.Carregar()
	if err != nil {
		return nil, err
	}

	pedidos := make([]entity.PedidoDetalheEntity, 0, len(cen.Pedidos))
	for _, p := range cen.Pedidos {
		if len(filtro) > 0 && !filtro[p.Status] {
			continue
		}
		pedidos = append(pedidos, detalhar(cen, p))
	}
	sort.SliceStable(pedidos, func(i, j int) bool {
		a, b := pedidos[i], pedidos[j]
		if !a.DataEntrega.Equal(b.DataEntrega) {
			return a.DataEntrega.Before(b.DataEntrega)
		}
		return a.Numero < b.Numero
	})
	return pedidos, nil
}
