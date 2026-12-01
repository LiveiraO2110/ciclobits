package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/ordem_producao"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Interfaces (lado consumidor) dos use cases usados pelo controller.
type ordensListador interface {
	Listar(filtro repository.FiltroOrdens) ([]entity.OrdemProducaoEntity, error)
}

type ordemCriador interface {
	Criar(nova usecase.NovaOrdem) (entity.OrdemProducaoEntity, error)
}

type ordemObtentor interface {
	Obter(numero string) (entity.OrdemProducaoEntity, error)
}

type ordemEditor interface {
	Editar(numero string, alt usecase.AlteracaoOrdem) (entity.OrdemProducaoEntity, error)
}

type apontamentosListador interface {
	Listar(numero string) ([]entity.ApontamentoEntity, error)
}

type apontamentoRegistrador interface {
	Registrar(numero string, novo usecase.NovoApontamento) (entity.OrdemProducaoEntity, error)
}

type OrdemProducaoController struct {
	listar                ordensListador
	criar                 ordemCriador
	obter                 ordemObtentor
	editar                ordemEditor
	listar_apontamentos   apontamentosListador
	registrar_apontamento apontamentoRegistrador
}

func NewOrdemProducaoController(
	listar ordensListador,
	criar ordemCriador,
	obter ordemObtentor,
	editar ordemEditor,
	listar_apontamentos apontamentosListador,
	registrar_apontamento apontamentoRegistrador,
) *OrdemProducaoController {
	return &OrdemProducaoController{listar: listar, criar: criar, obter: obter, editar: editar, listar_apontamentos: listar_apontamentos, registrar_apontamento: registrar_apontamento}
}

// Listar atende GET /ordens-producao?linha=&status=a,b&pedido=.
func (oc *OrdemProducaoController) Listar(c *gin.Context) {
	filtro := repository.FiltroOrdens{
		Linha:  c.Query("linha"),
		Pedido: c.Query("pedido"),
	}
	// status aceita "a,b" (style form, explode false) e também status=a&status=b.
	for _, valor := range c.QueryArray("status") {
		for _, s := range strings.Split(valor, ",") {
			if s = strings.TrimSpace(s); s != "" {
				filtro.Status = append(filtro.Status, s)
			}
		}
	}

	ordens, err := oc.listar.Listar(filtro)
	if err != nil {
		responderErro(c, err)
		return
	}

	resposta := make([]dto.OrdemProducaoDTO, 0, len(ordens))
	for _, o := range ordens {
		resposta = append(resposta, mapper.ToOrdemProducaoDTO(o))
	}
	c.JSON(http.StatusOK, resposta)
}

// Criar atende POST /ordens-producao.
func (oc *OrdemProducaoController) Criar(c *gin.Context) {
	var req dto.OrdemEntradaRequest
	if !lerJSON(c, &req) {
		return
	}

	v := campos{}
	v.obrigatorio("produto", req.Produto != nil)
	v.obrigatorio("quantidade_planejada", req.QuantidadePlanejada != nil)
	v.obrigatorio("linha", req.Linha != nil)
	v.obrigatorio("prioridade", req.Prioridade != nil)
	inicio := v.data("data_inicio_prevista", req.DataInicioPrevista, true)
	fim := v.data("data_fim_prevista", req.DataFimPrevista, true)
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	ordem, err := oc.criar.Criar(usecase.NovaOrdem{
		Numero:              req.Numero,
		Produto:             *req.Produto,
		Pedido:              req.Pedido,
		QuantidadePlanejada: *req.QuantidadePlanejada,
		Linha:               *req.Linha,
		Prioridade:          *req.Prioridade,
		DataInicioPrevista:  *inicio,
		DataFimPrevista:     *fim,
		Observacao:          req.Observacao,
	})
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToOrdemProducaoDTO(ordem))
}

// Obter atende GET /ordens-producao/{numero}.
func (oc *OrdemProducaoController) Obter(c *gin.Context) {
	ordem, err := oc.obter.Obter(c.Param("numero"))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToOrdemProducaoDTO(ordem))
}

// Editar atende PATCH /ordens-producao/{numero}. Só os campos enviados são alterados;
// campos readOnly ou desconhecidos são ignorados.
func (oc *OrdemProducaoController) Editar(c *gin.Context) {
	var corpo map[string]json.RawMessage
	if !lerJSON(c, &corpo) {
		return
	}

	alt := usecase.AlteracaoOrdem{}
	v := campos{}
	informados := 0

	decodificar := func(campo string, destino any) bool {
		bruto, ok := corpo[campo]
		if !ok {
			return false
		}
		informados++
		if err := json.Unmarshal(bruto, destino); err != nil {
			v.detalhes = append(v.detalhes, erro.Detalhe{Campo: campo, Mensagem: "tipo inválido"})
			return false
		}
		return true
	}
	// Campos que não aceitam null.
	naoNulo := func(campo string, nulo bool) {
		if nulo {
			v.detalhes = append(v.detalhes, erro.Detalhe{Campo: campo, Mensagem: "não pode ser nulo"})
		}
	}

	if decodificar("prioridade", &alt.Prioridade) {
		naoNulo("prioridade", alt.Prioridade == nil)
	}
	if decodificar("linha", &alt.Linha) {
		naoNulo("linha", alt.Linha == nil)
	}
	if decodificar("sequencia_programacao", &alt.SequenciaProgramacao) {
		naoNulo("sequencia_programacao", alt.SequenciaProgramacao == nil)
	}
	if decodificar("status", &alt.Status) {
		naoNulo("status", alt.Status == nil)
	}
	var inicio, fim *string
	if decodificar("data_inicio_prevista", &inicio) {
		naoNulo("data_inicio_prevista", inicio == nil)
		alt.DataInicioPrevista = v.data("data_inicio_prevista", inicio, false)
	}
	if decodificar("data_fim_prevista", &fim) {
		naoNulo("data_fim_prevista", fim == nil)
		alt.DataFimPrevista = v.data("data_fim_prevista", fim, false)
	}
	if decodificar("observacao", &alt.Observacao) {
		alt.ObservacaoInformada = true
	}

	if informados == 0 {
		v.detalhes = append(v.detalhes, erro.Detalhe{Campo: "", Mensagem: "informe ao menos um campo para alterar"})
	}
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	ordem, err := oc.editar.Editar(c.Param("numero"), alt)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToOrdemProducaoDTO(ordem))
}

// ListarApontamentos atende GET /ordens-producao/{numero}/apontamentos.
func (oc *OrdemProducaoController) ListarApontamentos(c *gin.Context) {
	apontamentos, err := oc.listar_apontamentos.Listar(c.Param("numero"))
	if err != nil {
		responderErro(c, err)
		return
	}

	resposta := make([]dto.ApontamentoDTO, 0, len(apontamentos))
	for _, a := range apontamentos {
		resposta = append(resposta, mapper.ToApontamentoDTO(a))
	}
	c.JSON(http.StatusOK, resposta)
}

// RegistrarApontamento atende POST /ordens-producao/{numero}/apontamentos.
func (oc *OrdemProducaoController) RegistrarApontamento(c *gin.Context) {
	var req dto.ApontamentoEntradaRequest
	if !lerJSON(c, &req) {
		return
	}

	v := campos{}
	data := v.data("data", req.Data, true)
	v.obrigatorio("quantidade_produzida", req.QuantidadeProduzida != nil)
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	refugada := 0
	if req.QuantidadeRefugada != nil {
		refugada = *req.QuantidadeRefugada
	}

	ordem, err := oc.registrar_apontamento.Registrar(c.Param("numero"), usecase.NovoApontamento{
		Data:                *data,
		QuantidadeProduzida: *req.QuantidadeProduzida,
		QuantidadeRefugada:  refugada,
	})
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToOrdemProducaoDTO(ordem))
}
