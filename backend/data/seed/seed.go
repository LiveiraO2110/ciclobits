// Package seed carrega os dados iniciais (arquivos *.json desta pasta) no banco.
//
// Os JSON seguem o formato do contrato da API (docs/openapi.yaml); cada arquivo
// é lido numa struct própria e convertido para os models do GORM.
package seed

import (
	"embed"
	"encoding/json"
	"fmt"
	"time"

	"ciclobits/internal/app/persistence/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

//go:embed *.json
var arquivos embed.FS

const formatoData = "2006-01-02"

// Popular insere os dados do seed apenas se o banco estiver vazio.
// Retorna true se os dados foram inseridos.
func Popular(db *gorm.DB) (bool, error) {
	var total int64
	if err := db.Model(&model.LinhaProducao{}).Count(&total).Error; err != nil {
		return false, err
	}
	if total > 0 {
		return false, nil
	}
	return true, db.Transaction(inserirTudo)
}

// Restaurar apaga todos os dados (inclusive os com soft delete) e recarrega o seed.
func Restaurar(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := apagarTudo(tx); err != nil {
			return err
		}
		return inserirTudo(tx)
	})
}

func apagarTudo(tx *gorm.DB) error {
	// Ordem inversa das dependências (filhos antes dos pais).
	tabelas := []any{
		&model.Apontamento{}, &model.OrdemProducao{}, &model.Pedido{}, &model.Estoque{},
		&model.Componente{}, &model.EstruturaProduto{}, &model.RoteiroEtapa{}, &model.Produto{},
		&model.Material{}, &model.Recurso{}, &model.LinhaProducao{},
	}
	for _, t := range tabelas {
		if err := tx.Unscoped().Where("1 = 1").Delete(t).Error; err != nil {
			return err
		}
	}
	return nil
}

func inserirTudo(tx *gorm.DB) error {
	// Ordem das dependências (pais antes dos filhos).
	etapas := []struct {
		arquivo string
		fn      func(*gorm.DB, []byte) error
	}{
		{"linha.json", seedLinhas},
		{"recursos.json", seedRecursos},
		{"materiais.json", seedMateriais},
		{"produtos.json", seedProdutos},
		{"estrutura_produtos.json", seedEstruturas},
		{"estoque.json", seedEstoque},
		{"pedidos.json", seedPedidos},
		{"ordens_producao.json", seedOrdens},
		{"apontamento.json", seedApontamentos},
	}
	for _, e := range etapas {
		b, err := arquivos.ReadFile(e.arquivo)
		if err != nil {
			return err
		}
		if err := e.fn(tx, b); err != nil {
			return fmt.Errorf("seed %s: %w", e.arquivo, err)
		}
	}
	return nil
}

func ler[T any](b []byte) ([]T, error) {
	var itens []T
	err := json.Unmarshal(b, &itens)
	return itens, err
}

func data(s string) (time.Time, error) {
	return time.Parse(formatoData, s)
}

func dataOpcional(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	d, err := data(*s)
	return &d, err
}

// ---------- Linhas ----------

type linhaSeed struct {
	Codigo          string `json:"codigo"`
	Nome            string `json:"nome"`
	Responsavel     string `json:"responsavel"`
	CapacidadeUnDia int16  `json:"capacidade_un_dia"`
}

func seedLinhas(tx *gorm.DB, b []byte) error {
	itens, err := ler[linhaSeed](b)
	if err != nil {
		return err
	}
	for _, l := range itens {
		m := model.LinhaProducao{
			Codigo: l.Codigo, Nome: l.Nome, Responsavel: l.Responsavel, CapacidadeUnDia: l.CapacidadeUnDia,
		}
		if err := tx.Create(&m).Error; err != nil {
			return fmt.Errorf("linha %s: %w", l.Codigo, err)
		}
	}
	return nil
}

// ---------- Recursos ----------

type recursoSeed struct {
	Codigo             string  `json:"codigo"`
	Descricao          string  `json:"descricao"`
	Tipo               string  `json:"tipo"`
	CapacidadeHorasDia float64 `json:"capacidade_horas_dia"`
	Status             string  `json:"status"`
	Linha              *string `json:"linha"`
}

func seedRecursos(tx *gorm.DB, b []byte) error {
	itens, err := ler[recursoSeed](b)
	if err != nil {
		return err
	}
	for _, r := range itens {
		m := model.Recurso{
			Codigo: r.Codigo, Descricao: r.Descricao, Tipo: r.Tipo,
			CapacidadeHorasDia: r.CapacidadeHorasDia, Status: r.Status, LinhaCodigo: r.Linha,
		}
		if err := tx.Create(&m).Error; err != nil {
			return fmt.Errorf("recurso %s: %w", r.Codigo, err)
		}
	}
	return nil
}

// ---------- Materiais ----------

type materialSeed struct {
	Codigo             string `json:"codigo"`
	Descricao          string `json:"descricao"`
	Tipo               string `json:"tipo"`
	UnidadeMedida      string `json:"unidade_medida"`
	PrazoReposicaoDias *int16 `json:"prazo_reposicao_dias"`
}

func seedMateriais(tx *gorm.DB, b []byte) error {
	itens, err := ler[materialSeed](b)
	if err != nil {
		return err
	}
	for _, x := range itens {
		m := model.Material{
			Codigo: x.Codigo, Descricao: x.Descricao, Tipo: x.Tipo,
			UnidadeMedida: x.UnidadeMedida, PrazoReposicaoDias: x.PrazoReposicaoDias,
		}
		if err := tx.Create(&m).Error; err != nil {
			return fmt.Errorf("material %s: %w", x.Codigo, err)
		}
	}
	return nil
}

// ---------- Produtos e roteiro ----------

type produtoSeed struct {
	Codigo             string  `json:"codigo"`
	Descricao          string  `json:"descricao"`
	UnidadeMedida      string  `json:"unidade_medida"`
	LoteMinimo         int16   `json:"lote_minimo"`
	Ativo              bool    `json:"ativo"`
	Linha              *string `json:"linha"`
	Categoria          *string `json:"categoria"`
	DescricaoDetalhada *string `json:"descricao_detalhada"`
	Roteiro            []struct {
		Sequencia        int     `json:"sequencia"`
		Recurso          string  `json:"recurso"`
		TempoUnitarioMin float64 `json:"tempo_unitario_min"`
	} `json:"roteiro"`
}

func seedProdutos(tx *gorm.DB, b []byte) error {
	itens, err := ler[produtoSeed](b)
	if err != nil {
		return err
	}
	for _, p := range itens {
		m := model.Produto{
			Codigo: p.Codigo, Descricao: p.Descricao, UnidadeMedida: p.UnidadeMedida,
			LoteMinimo: p.LoteMinimo, Ativo: p.Ativo, LinhaCodigo: p.Linha,
			Categoria: p.Categoria, DescricaoDetalhada: p.DescricaoDetalhada,
		}
		for _, e := range p.Roteiro {
			m.Roteiro = append(m.Roteiro, model.RoteiroEtapa{
				ID: uuid.New(), Sequencia: e.Sequencia,
				RecursoCodigo: e.Recurso, TempoUnitarioMin: e.TempoUnitarioMin,
			})
		}
		if err := tx.Omit("Roteiro.Produto", "Roteiro.Recurso").Create(&m).Error; err != nil {
			return fmt.Errorf("produto %s: %w", p.Codigo, err)
		}
	}
	return nil
}

// ---------- Estrutura de produtos ----------

type estruturaSeed struct {
	Produto     string `json:"produto"`
	Componentes []struct {
		Material        string   `json:"material"`
		Quantidade      float64  `json:"quantidade"`
		PerdaPercentual *float64 `json:"perda_percentual"`
	} `json:"componentes"`
}

func seedEstruturas(tx *gorm.DB, b []byte) error {
	itens, err := ler[estruturaSeed](b)
	if err != nil {
		return err
	}
	for _, e := range itens {
		m := model.EstruturaProduto{ID: uuid.New(), ProdutoCodigo: e.Produto}
		for _, c := range e.Componentes {
			m.Componentes = append(m.Componentes, model.Componente{
				ID: uuid.New(), MaterialCodigo: c.Material,
				Quantidade: c.Quantidade, PerdaPercentual: c.PerdaPercentual,
			})
		}
		if err := tx.Omit("Produto", "Componentes.Material").Create(&m).Error; err != nil {
			return fmt.Errorf("estrutura %s: %w", e.Produto, err)
		}
	}
	return nil
}

// ---------- Estoque ----------

type estoqueSeed struct {
	Material             string  `json:"material"`
	QuantidadeDisponivel float64 `json:"quantidade_disponivel"`
	QuantidadeReservada  float64 `json:"quantidade_reservada"`
	EstoqueMinimo        float64 `json:"estoque_minimo"`
	DataAtualizacao      string  `json:"data_atualizacao"`
}

func seedEstoque(tx *gorm.DB, b []byte) error {
	itens, err := ler[estoqueSeed](b)
	if err != nil {
		return err
	}
	for _, e := range itens {
		d, err := data(e.DataAtualizacao)
		if err != nil {
			return fmt.Errorf("estoque %s: %w", e.Material, err)
		}
		m := model.Estoque{
			ID: uuid.New(), MaterialCodigo: e.Material,
			QuantidadeDisponivel: e.QuantidadeDisponivel, QuantidadeReservada: e.QuantidadeReservada,
			EstoqueMinimo: e.EstoqueMinimo, DataAtualizacao: d,
		}
		if err := tx.Omit("Material").Create(&m).Error; err != nil {
			return fmt.Errorf("estoque %s: %w", e.Material, err)
		}
	}
	return nil
}

// ---------- Pedidos ----------

type pedidoSeed struct {
	Numero      string `json:"numero"`
	Cliente     string `json:"cliente"`
	Produto     string `json:"produto"`
	Quantidade  int16  `json:"quantidade"`
	DataPedido  string `json:"data_pedido"`
	DataEntrega string `json:"data_entrega"`
	Prioridade  string `json:"prioridade"`
	Status      string `json:"status"`
}

func seedPedidos(tx *gorm.DB, b []byte) error {
	itens, err := ler[pedidoSeed](b)
	if err != nil {
		return err
	}
	for _, p := range itens {
		dp, err := data(p.DataPedido)
		if err != nil {
			return fmt.Errorf("pedido %s: %w", p.Numero, err)
		}
		de, err := data(p.DataEntrega)
		if err != nil {
			return fmt.Errorf("pedido %s: %w", p.Numero, err)
		}
		m := model.Pedido{
			Numero: p.Numero, Cliente: p.Cliente, ProdutoCodigo: p.Produto, Quantidade: p.Quantidade,
			DataPedido: dp, DataEntrega: de, Prioridade: p.Prioridade, Status: p.Status,
		}
		if err := tx.Omit("Produto").Create(&m).Error; err != nil {
			return fmt.Errorf("pedido %s: %w", p.Numero, err)
		}
	}
	return nil
}

// ---------- Ordens de produção ----------

type ordemSeed struct {
	Numero               string  `json:"numero"`
	Produto              string  `json:"produto"`
	Pedido               *string `json:"pedido"`
	Prioridade           string  `json:"prioridade"`
	Linha                string  `json:"linha"`
	SequenciaProgramacao int16   `json:"sequencia_programacao"`
	QuantidadePlanejada  int16   `json:"quantidade_planejada"`
	QuantidadeProduzida  int16   `json:"quantidade_produzida"`
	QuantidadeRefugada   int16   `json:"quantidade_refugada"`
	DataEmissao          string  `json:"data_emissao"`
	DataInicioPrevista   string  `json:"data_inicio_prevista"`
	DataFimPrevista      string  `json:"data_fim_prevista"`
	DataConclusao        *string `json:"data_conclusao"`
	Status               string  `json:"status"`
	Observacao           *string `json:"observacao"`
}

func seedOrdens(tx *gorm.DB, b []byte) error {
	itens, err := ler[ordemSeed](b)
	if err != nil {
		return err
	}
	for _, o := range itens {
		emissao, err1 := data(o.DataEmissao)
		inicio, err2 := data(o.DataInicioPrevista)
		fim, err3 := data(o.DataFimPrevista)
		conclusao, err4 := dataOpcional(o.DataConclusao)
		for _, err := range []error{err1, err2, err3, err4} {
			if err != nil {
				return fmt.Errorf("ordem %s: %w", o.Numero, err)
			}
		}
		m := model.OrdemProducao{
			Numero: o.Numero, LinhaCodigo: o.Linha, ProdutoCodigo: o.Produto, PedidoNumero: o.Pedido,
			Prioridade: o.Prioridade, SequenciaProgramacao: o.SequenciaProgramacao,
			QuantidadePlanejada: o.QuantidadePlanejada, QuantidadeProduzida: o.QuantidadeProduzida,
			QuantidadeRefugada: o.QuantidadeRefugada, DataEmissao: emissao,
			DataInicioPrevista: inicio, DataFimPrevista: fim, DataConclusao: conclusao,
			Status: o.Status, Observacao: o.Observacao,
		}
		if err := tx.Omit("LinhaProducao", "Produto", "Pedido").Create(&m).Error; err != nil {
			return fmt.Errorf("ordem %s: %w", o.Numero, err)
		}
	}
	return nil
}

// ---------- Apontamentos ----------

type apontamentoSeed struct {
	ID                  uint   `json:"id"`
	Ordem               string `json:"ordem"`
	Data                string `json:"data"`
	QuantidadeProduzida int16  `json:"quantidade_produzida"`
	QuantidadeRefugada  int16  `json:"quantidade_refugada"`
}

func seedApontamentos(tx *gorm.DB, b []byte) error {
	itens, err := ler[apontamentoSeed](b)
	if err != nil {
		return err
	}
	for _, a := range itens {
		d, err := data(a.Data)
		if err != nil {
			return fmt.Errorf("apontamento %d: %w", a.ID, err)
		}
		m := model.Apontamento{
			ID: a.ID, OrdemProducaoNumero: a.Ordem, Data: d,
			QuantidadeProduzida: a.QuantidadeProduzida, QuantidadeRefugada: a.QuantidadeRefugada,
		}
		if err := tx.Omit("OrdemProducao").Create(&m).Error; err != nil {
			return fmt.Errorf("apontamento %d: %w", a.ID, err)
		}
	}
	return nil
}
