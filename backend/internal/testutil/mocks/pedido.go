package mocks

import "ciclobits/internal/app/persistence/model"

// --- Pedido (gravação) --- //

// PedidoGravacaoRepo cobre as operações usadas na criação de pedidos (POST /pedidos).
type PedidoGravacaoRepo struct {
	ExisteNumeroFn  func(numero string) (bool, error)
	ProximoNumeroFn func() (string, error)
	CriarFn         func(pedido model.Pedido) error

	// Registro das chamadas de escrita.
	Criados []model.Pedido
}

func (m *PedidoGravacaoRepo) ExisteNumero(numero string) (bool, error) {
	if m.ExisteNumeroFn == nil {
		return false, nil
	}
	return m.ExisteNumeroFn(numero)
}

func (m *PedidoGravacaoRepo) ProximoNumero() (string, error) {
	if m.ProximoNumeroFn == nil {
		return "", nil
	}
	return m.ProximoNumeroFn()
}

func (m *PedidoGravacaoRepo) Criar(pedido model.Pedido) error {
	m.Criados = append(m.Criados, pedido)
	if m.CriarFn == nil {
		return nil
	}
	return m.CriarFn(pedido)
}
