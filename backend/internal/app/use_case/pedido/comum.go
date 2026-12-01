package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"sort"
)

// statusPedidoValido: domínio de StatusPedido.
func statusPedidoValido(s string) bool {
	switch s {
	case model.PedidoAceito, model.PedidoPendente, model.PedidoEmProducao, model.PedidoAtendido, model.PedidoCancelado:
		return true
	}
	return false
}

func erroStatusInvalido(s string) error {
	return erro.RequisicaoInvalida("STATUS_INVALIDO", "Status de pedido inválido: "+s+".",
		erro.Detalhe{Campo: "status", Mensagem: "use aceito, pendente, em_producao, atendido ou cancelado"})
}

// detalhar monta o PedidoDetalhe a partir do cenário (produção, prazo, materiais e ordens).
func detalhar(cen *regras.Cenario, p entity.PedidoEntity) entity.PedidoDetalheEntity {
	d := entity.PedidoDetalheEntity{
		PedidoEntity:        p,
		QuantidadeProduzida: cen.QuantidadeProduzida(p.Numero),
		QuantidadeAProduzir: cen.QuantidadeAProduzir(p),
		DiasParaEntrega:     regras.DiasEntre(cen.Referencia, p.DataEntrega),
		Ordens:              []entity.ResumoOrdemEntity{},
	}

	if regras.PedidoAberto(p) {
		situacao := entity.MateriaisAtendivel
		if len(cen.FaltasDoPedido(p.Numero)) > 0 {
			situacao = entity.MateriaisFaltaMaterial
		}
		d.Materiais = &situacao
	}

	for _, o := range cen.Ordens {
		if o.Pedido != nil && o.Pedido.Numero == p.Numero {
			d.Ordens = append(d.Ordens, entity.ResumoOrdemEntity{Numero: o.Numero, Status: o.Status, Atrasada: o.Atrasada})
		}
	}
	sort.Slice(d.Ordens, func(i, j int) bool { return d.Ordens[i].Numero < d.Ordens[j].Numero })
	return d
}

// pedidoDoCenario busca o pedido no cenário já detalhado.
func pedidoDoCenario(cen *regras.Cenario, numero string) (entity.PedidoDetalheEntity, error) {
	for _, p := range cen.Pedidos {
		if p.Numero == numero {
			return detalhar(cen, p), nil
		}
	}
	return entity.PedidoDetalheEntity{}, erro.NaoEncontrado("PEDIDO_NAO_ENCONTRADO", "Pedido "+numero+" não encontrado.")
}
