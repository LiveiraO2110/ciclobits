package regras

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"sort"
	"strings"
	"time"
)

// Falta de um material para atender uma demanda (pedido ou ordem para estoque).
type Falta struct {
	Material   entity.MaterialEntity
	Quantidade float64
}

// Cenario é a fotografia do planejamento usada pelos cálculos que cruzam
// pedidos, ordens e estoque: atrasos, folga e falta de material.
type Cenario struct {
	Referencia time.Time
	Pedidos    []entity.PedidoEntity
	Ordens     []entity.OrdemProducaoEntity

	produzidoPorPedido map[string]int
	faltas             map[string][]Falta // chave: chaveDemanda(...)
}

// Interfaces mínimas dos repositórios usados pelo carregador (permitem mocks nos testes).
type pedidoRepositorio interface {
	Listar() ([]model.Pedido, error)
}

type ordemRepositorio interface {
	Listar(filtro repository.FiltroOrdens) ([]model.OrdemProducao, error)
}

type estruturaRepositorio interface {
	Listar() ([]model.EstruturaProduto, error)
}

type estoqueRepositorio interface {
	Listar() ([]model.Estoque, error)
}

// CarregadorCenario lê do banco os dados necessários para montar o Cenario.
type CarregadorCenario struct {
	pedidoRepo    pedidoRepositorio
	ordemRepo     ordemRepositorio
	estruturaRepo estruturaRepositorio
	estoqueRepo   estoqueRepositorio
}

func NewCarregadorCenario(
	pedidoRepo pedidoRepositorio,
	ordemRepo ordemRepositorio,
	estruturaRepo estruturaRepositorio,
	estoqueRepo estoqueRepositorio,
) *CarregadorCenario {
	return &CarregadorCenario{pedidoRepo: pedidoRepo, ordemRepo: ordemRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo}
}

func (c *CarregadorCenario) Carregar() (*Cenario, error) {
	pedidosModel, err := c.pedidoRepo.Listar()
	if err != nil {
		return nil, err
	}
	ordensModel, err := c.ordemRepo.Listar(repository.FiltroOrdens{})
	if err != nil {
		return nil, err
	}
	estruturasModel, err := c.estruturaRepo.Listar()
	if err != nil {
		return nil, err
	}
	estoqueModel, err := c.estoqueRepo.Listar()
	if err != nil {
		return nil, err
	}

	return MontarCenario(DataReferencia(), pedidosModel, ordensModel, estruturasModel, estoqueModel), nil
}

// MontarCenario calcula o Cenario a partir dos dados já carregados: reserva o saldo
// livre por prazo e preenche atrasada, dias_de_folga e aviso_material das ordens.
func MontarCenario(
	referencia time.Time,
	pedidosModel []model.Pedido,
	ordensModel []model.OrdemProducao,
	estruturasModel []model.EstruturaProduto,
	estoqueModel []model.Estoque,
) *Cenario {
	cen := &Cenario{
		Referencia:         referencia,
		produzidoPorPedido: map[string]int{},
	}
	for _, m := range pedidosModel {
		cen.Pedidos = append(cen.Pedidos, mapper.ToPedidoEntity(m))
	}
	for _, m := range ordensModel {
		o := mapper.ToOrdemProducaoEntity(m)
		if o.Pedido != nil {
			cen.produzidoPorPedido[o.Pedido.Numero] += int(o.QuantidadeProduzida)
		}
		cen.Ordens = append(cen.Ordens, o)
	}

	estruturas := map[string][]entity.ComponenteEntity{}
	for _, m := range estruturasModel {
		e := mapper.ToEstruturaProdutoEntity(m)
		estruturas[e.Produto.Codigo] = e.Componentes
	}
	saldos := map[string]float64{}
	for _, m := range estoqueModel {
		e := mapper.ToEstoqueEntity(m)
		saldos[e.Material.Codigo] = SaldoLivre(e)
	}

	cen.faltas = reservarMateriais(cen.demandas(), estruturas, saldos)

	for i := range cen.Ordens {
		cen.calcularOrdem(&cen.Ordens[i])
	}
	return cen
}

// PedidoAberto: pedido que ainda pode precisar de produção.
func PedidoAberto(p entity.PedidoEntity) bool {
	return p.Status == model.PedidoAceito || p.Status == model.PedidoPendente || p.Status == model.PedidoEmProducao
}

// QuantidadeAProduzir = quantidade − Σ quantidade_produzida das ordens vinculadas (mínimo 0).
func (c *Cenario) QuantidadeAProduzir(p entity.PedidoEntity) int {
	return max(int(p.Quantidade)-c.produzidoPorPedido[p.Numero], 0)
}

// QuantidadeProduzida = Σ quantidade_produzida das ordens vinculadas ao pedido.
func (c *Cenario) QuantidadeProduzida(numero string) int {
	return c.produzidoPorPedido[numero]
}

// FaltasDoPedido retorna os materiais que faltam para o pedido, após a reserva por prazo.
func (c *Cenario) FaltasDoPedido(numero string) []Falta {
	return c.faltas[chaveDemanda("pedido", numero)]
}

// FaltasDaOrdem: ordens de pedido herdam a falta do pedido; ordens para estoque têm a própria.
func (c *Cenario) FaltasDaOrdem(o entity.OrdemProducaoEntity) []Falta {
	if !OrdemAberta(o.Status) {
		return nil
	}
	if o.Pedido != nil {
		return c.FaltasDoPedido(o.Pedido.Numero)
	}
	return c.faltas[chaveDemanda("ordem", o.Numero)]
}

// Ordem retorna a ordem do cenário (já com os campos calculados).
func (c *Cenario) Ordem(numero string) (entity.OrdemProducaoEntity, bool) {
	for _, o := range c.Ordens {
		if o.Numero == numero {
			return o, true
		}
	}
	return entity.OrdemProducaoEntity{}, false
}

// calcularOrdem preenche atrasada, dias_de_folga e aviso_material.
func (c *Cenario) calcularOrdem(o *entity.OrdemProducaoEntity) {
	o.Atrasada = OrdemAberta(o.Status) && o.DataFimPrevista.Before(c.Referencia)

	o.DiasDeFolga = nil
	if o.Pedido != nil && !o.Pedido.DataEntrega.IsZero() {
		folga := DiasEntre(o.DataFimPrevista, o.Pedido.DataEntrega)
		o.DiasDeFolga = &folga
	}

	o.AvisoMaterial = AvisoMaterial(c.FaltasDaOrdem(*o))
}

// AvisoMaterial monta o texto, ex.: "Falta material - Quadro carbono speed (6 un)".
func AvisoMaterial(faltas []Falta) *string {
	if len(faltas) == 0 {
		return nil
	}
	aviso := "Falta material - " + DescreverFaltas(faltas)
	return &aviso
}

// DescreverFaltas, ex.: "Quadro carbono speed (6 un), Garfo carbono speed (2 un)".
func DescreverFaltas(faltas []Falta) string {
	partes := make([]string, 0, len(faltas))
	for _, f := range faltas {
		partes = append(partes, f.Material.Descricao+" ("+FormatarQuantidade(f.Quantidade, f.Material.UnidadeMedida)+")")
	}
	return strings.Join(partes, ", ")
}

type demanda struct {
	chave      string
	produto    string
	quantidade int
	prazo      time.Time
}

func chaveDemanda(tipo, numero string) string {
	return tipo + ":" + numero
}

// demandas: pedidos abertos com quantidade a produzir e ordens abertas para estoque (sem pedido).
func (c *Cenario) demandas() []demanda {
	var ds []demanda
	for _, p := range c.Pedidos {
		if qtd := c.QuantidadeAProduzir(p); PedidoAberto(p) && qtd > 0 {
			ds = append(ds, demanda{chaveDemanda("pedido", p.Numero), p.Produto.Codigo, qtd, p.DataEntrega})
		}
	}
	for _, o := range c.Ordens {
		if qtd := QuantidadeRestante(o); o.Pedido == nil && OrdemAberta(o.Status) && qtd > 0 {
			ds = append(ds, demanda{chaveDemanda("ordem", o.Numero), o.Produto.Codigo, qtd, o.DataFimPrevista})
		}
	}
	return ds
}

// reservarMateriais consome o saldo livre atendendo primeiro a demanda de prazo mais próximo
// e retorna, por demanda, o que faltou de cada material.
func reservarMateriais(
	demandas []demanda,
	estruturas map[string][]entity.ComponenteEntity,
	saldos map[string]float64,
) map[string][]Falta {
	sort.SliceStable(demandas, func(i, j int) bool {
		if !demandas[i].prazo.Equal(demandas[j].prazo) {
			return demandas[i].prazo.Before(demandas[j].prazo)
		}
		return demandas[i].chave < demandas[j].chave
	})

	faltas := map[string][]Falta{}
	for _, d := range demandas {
		for _, comp := range estruturas[d.produto] {
			necessario := Necessidade(float64(d.quantidade), comp)
			disponivel := max(saldos[comp.Material.Codigo], 0)
			if disponivel >= necessario {
				saldos[comp.Material.Codigo] = Arredondar(disponivel - necessario)
				continue
			}
			saldos[comp.Material.Codigo] = 0
			faltas[d.chave] = append(faltas[d.chave], Falta{
				Material:   comp.Material,
				Quantidade: Arredondar(necessario - disponivel),
			})
		}
	}
	return faltas
}
