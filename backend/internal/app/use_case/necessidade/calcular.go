package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"sort"
)

// CalcularNecessidades calcula as necessidades de materiais dos pedidos, reservando primeiro para o prazo mais próximo, sem alterar dados (POST /necessidades/calcular).
//
// É uma simulação isolada: só os pedidos considerados na requisição disputam o saldo livre
// (quantidade_disponivel − quantidade_reservada); outros pedidos e ordens para estoque não são descontados.
type CalcularNecessidades struct {
	pedidoRepo    pedidoListador
	estruturaRepo estruturaListador
	estoqueRepo   estoqueListador
	ordemRepo     ordemListador
}

func NewCalcularNecessidades(
	pedidoRepo pedidoListador,
	estruturaRepo estruturaListador,
	estoqueRepo estoqueListador,
	ordemRepo ordemListador,
) *CalcularNecessidades {
	return &CalcularNecessidades{pedidoRepo: pedidoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo, ordemRepo: ordemRepo}
}

// Calcular considera os pedidos informados (repetidos são ignorados) ou, se nenhum for informado,
// todos os pedidos abertos (pendentes e em produção). Pedido atendido/cancelado informado entra
// com quantidade a produzir 0. Número inexistente = 404 PEDIDO_NAO_ENCONTRADO.
func (c *CalcularNecessidades) Calcular(numeros []string) (entity.NecessidadesEntity, error) {
	pedidosModel, err := c.pedidoRepo.Listar()
	if err != nil {
		return entity.NecessidadesEntity{}, err
	}
	ordensModel, err := c.ordemRepo.Listar(repository.FiltroOrdens{})
	if err != nil {
		return entity.NecessidadesEntity{}, err
	}
	estruturasModel, err := c.estruturaRepo.Listar()
	if err != nil {
		return entity.NecessidadesEntity{}, err
	}
	estoqueModel, err := c.estoqueRepo.Listar()
	if err != nil {
		return entity.NecessidadesEntity{}, err
	}

	// O Cenario fornece a quantidade a produzir de cada pedido (descontando as ordens vinculadas).
	cen := regras.MontarCenario(regras.DataReferencia(), pedidosModel, ordensModel, nil, nil)

	pedidos, err := selecionarPedidos(cen.Pedidos, numeros)
	if err != nil {
		return entity.NecessidadesEntity{}, err
	}
	sort.SliceStable(pedidos, func(i, j int) bool {
		if !pedidos[i].DataEntrega.Equal(pedidos[j].DataEntrega) {
			return pedidos[i].DataEntrega.Before(pedidos[j].DataEntrega)
		}
		return pedidos[i].Numero < pedidos[j].Numero
	})

	estruturas := map[string][]entity.ComponenteEntity{}
	for _, m := range estruturasModel {
		e := mapper.ToEstruturaProdutoEntity(m)
		estruturas[e.Produto.Codigo] = e.Componentes
	}
	estoques := map[string]entity.EstoqueEntity{}
	saldos := map[string]float64{}
	for _, m := range estoqueModel {
		e := mapper.ToEstoqueEntity(m)
		estoques[e.Material.Codigo] = e
		saldos[e.Material.Codigo] = regras.SaldoLivre(e)
	}

	// Demandas: só pedidos abertos com quantidade a produzir.
	demandas := make([]regras.DemandaPedido, 0, len(pedidos))
	qtdAProduzir := map[string]int{}
	for _, p := range pedidos {
		qtd := 0
		if regras.PedidoAberto(p) {
			qtd = cen.QuantidadeAProduzir(p)
		}
		qtdAProduzir[p.Numero] = qtd
		if qtd > 0 {
			demandas = append(demandas, regras.DemandaPedido{
				Numero: p.Numero, Produto: p.Produto.Codigo, Quantidade: qtd, DataEntrega: p.DataEntrega,
			})
		}
	}
	faltas := regras.ReservarPedidos(demandas, estruturas, saldos)

	resultado := entity.NecessidadesEntity{
		Pedidos:   make([]entity.PedidoNecessidadeEntity, 0, len(pedidos)),
		Materiais: make([]entity.MaterialNecessarioEntity, 0),
	}

	// Pedidos, com as faltas após a reserva por prazo.
	for _, p := range pedidos {
		item := entity.PedidoNecessidadeEntity{
			Pedido:              p,
			QuantidadeAProduzir: qtdAProduzir[p.Numero],
			Situacao:            entity.SituacaoPedidoAtendivel,
			MateriaisEmFalta:    make([]entity.MaterialEmFaltaEntity, 0),
		}
		for _, f := range faltas[p.Numero] {
			item.MateriaisEmFalta = append(item.MateriaisEmFalta, entity.MaterialEmFaltaEntity{Material: f.Material, Falta: f.Quantidade})
		}
		if len(item.MateriaisEmFalta) > 0 {
			item.Situacao = entity.SituacaoPedidoFaltaMaterial
		} else {
			resultado.Resumo.PedidosAtendiveis++
		}
		resultado.Pedidos = append(resultado.Pedidos, item)
	}

	// Materiais: necessidade total dos pedidos considerados.
	necessario := map[string]float64{}
	materiais := map[string]entity.MaterialEntity{}
	for _, d := range demandas {
		for _, comp := range estruturas[d.Produto] {
			necessario[comp.Material.Codigo] += regras.Necessidade(float64(d.Quantidade), comp)
			materiais[comp.Material.Codigo] = comp.Material
		}
	}
	codigos := make([]string, 0, len(materiais))
	for codigo := range materiais {
		codigos = append(codigos, codigo)
	}
	sort.Strings(codigos)
	for _, codigo := range codigos {
		estoque := estoques[codigo] // material sem estoque = saldo 0, mínimo 0
		nec := regras.Arredondar(necessario[codigo])
		saldoLivre := regras.SaldoLivre(estoque)
		situacao := regras.SituacaoMaterial(nec, saldoLivre, estoque.EstoqueMinimo)
		if situacao == entity.SituacaoFalta {
			resultado.Resumo.ItensEmFalta++
		}
		resultado.Materiais = append(resultado.Materiais, entity.MaterialNecessarioEntity{
			Material:   materiais[codigo],
			Necessario: nec,
			SaldoLivre: saldoLivre,
			Saldo:      regras.Arredondar(saldoLivre - nec),
			Situacao:   situacao,
		})
	}

	resultado.Resumo.ItensCalculados = len(resultado.Materiais)
	resultado.Resumo.PedidosTotal = len(resultado.Pedidos)
	return resultado, nil
}

// selecionarPedidos devolve os pedidos informados (sem repetição) ou, sem números, os abertos.
func selecionarPedidos(todos []entity.PedidoEntity, numeros []string) ([]entity.PedidoEntity, error) {
	if len(numeros) == 0 {
		var abertos []entity.PedidoEntity
		for _, p := range todos {
			if regras.PedidoAberto(p) {
				abertos = append(abertos, p)
			}
		}
		return abertos, nil
	}

	porNumero := make(map[string]entity.PedidoEntity, len(todos))
	for _, p := range todos {
		porNumero[p.Numero] = p
	}
	vistos := map[string]bool{}
	var selecionados []entity.PedidoEntity
	for _, n := range numeros {
		if vistos[n] {
			continue
		}
		vistos[n] = true
		p, ok := porNumero[n]
		if !ok {
			return nil, erro.NaoEncontrado("PEDIDO_NAO_ENCONTRADO", "Pedido "+n+" não encontrado.")
		}
		selecionados = append(selecionados, p)
	}
	return selecionados, nil
}
