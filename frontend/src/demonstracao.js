import produtos from '../../backend/data/seed/produtos.json'
import materiais from '../../backend/data/seed/materiais.json'
import estruturas from '../../backend/data/seed/estrutura_produtos.json'
import pedidos from '../../backend/data/seed/pedidos.json'
import ordens from '../../backend/data/seed/ordens_producao.json'
import estoque from '../../backend/data/seed/estoque.json'
import linhas from '../../backend/data/seed/linha.json'
import recursos from '../../backend/data/seed/recursos.json'
import apontamentos from '../../backend/data/seed/apontamento.json'
import { data, dia, numero, ordemAberta, soma } from './formatos.js'

const referencia = estoque[0].data_atualizacao
const armazenamento = 'ciclobits-demo-v1'
let estado = structuredClone({ pedidos, ordens, estoque, apontamentos })
try {
  const salvo = localStorage.getItem(armazenamento)
  if (salvo) estado = JSON.parse(salvo)
} catch { /* O modo local também funciona sem armazenamento. */ }

function exigir(condicao, mensagem) {
  if (!condicao) throw new Error(mensagem)
}
const buscar = (lista, codigo) => lista.find(item => item.codigo === codigo)
const produto = codigo => buscar(produtos, codigo)
const material = codigo => buscar(materiais, codigo)
const posicao = codigo => estado.estoque.find(item => item.material === codigo)
const saldo = codigo => (posicao(codigo)?.quantidade_disponivel ?? 0) - (posicao(codigo)?.quantidade_reservada ?? 0)
const arredondar = valor => Number(valor.toFixed(9))
const situacao = (valor, codigo) => valor < 0 ? 'falta' : valor < (posicao(codigo)?.estoque_minimo ?? 0) ? 'abaixo_do_minimo' : 'suficiente'
const comparar = (a, b) => a.data_entrega.localeCompare(b.data_entrega) || a.numero.localeCompare(b.numero)
const pendentes = () => estado.pedidos.filter(p => ['pendente', 'em_producao'].includes(p.status)).sort(comparar)

function ordemDetalhe(ordem) {
  const pedido = estado.pedidos.find(p => p.numero === ordem.pedido)
  return {
    ...ordem, produto_descricao: produto(ordem.produto)?.descricao, cliente: pedido?.cliente,
    data_entrega_pedido: pedido?.data_entrega, quantidade_restante: Math.max(0, ordem.quantidade_planejada - ordem.quantidade_produzida),
    percentual_produzido: Math.min(100, Math.round(100 * ordem.quantidade_produzida / ordem.quantidade_planejada)),
    atrasada: ordemAberta(ordem) && ordem.data_fim_prevista < referencia,
    dias_de_folga: pedido ? dia(pedido.data_entrega) - dia(ordem.data_fim_prevista) : null,
  }
}

function pedidoDetalhe(pedido) {
  const ordens = estado.ordens.filter(o => o.pedido === pedido.numero).map(ordemDetalhe)
  const quantidade_produzida = soma(ordens, 'quantidade_produzida')
  return {
    ...pedido, ordens, quantidade_produzida, produto_descricao: produto(pedido.produto)?.descricao,
    quantidade_a_produzir: Math.max(0, pedido.quantidade - quantidade_produzida),
    dias_para_entrega: dia(pedido.data_entrega) - dia(referencia),
  }
}

function estrutura(codigo) {
  const p = produto(codigo)
  exigir(p, 'Produto não encontrado.')
  const componentes = (estruturas.find(e => e.produto === codigo)?.componentes || []).map(c => ({
    ...c, descricao: material(c.material)?.descricao, unidade_medida: material(c.material)?.unidade_medida,
    total_para_1_un: arredondar(c.quantidade * (1 + (c.perda_percentual || 0) / 100)), saldo_livre: saldo(c.material),
    tambem_usado_em: estruturas.filter(e => e.produto !== codigo && e.componentes.some(item => item.material === c.material)).map(e => e.produto),
  }))
  return { produto: { ...p, tempo_total_min: soma(p.roteiro, 'tempo_unitario_min') }, total_componentes: componentes.length, componentes }
}

function simular(codigo, quantidade) {
  exigir(Number.isInteger(quantidade) && quantidade > 0, 'Informe uma quantidade inteira positiva.')
  const { produto, componentes } = estrutura(codigo)
  const itens = componentes.map(c => {
    const necessario = arredondar(quantidade * c.total_para_1_un)
    return { ...c, necessario, quantidade_por_unidade: c.quantidade, situacao: necessario > c.saldo_livre ? 'falta' : 'suficiente' }
  })
  return { componentes: itens, abaixo_lote_minimo: quantidade < produto.lote_minimo, sem_faltas: itens.every(c => c.situacao !== 'falta') }
}

function necessidades(selecao) {
  const livres = new Map()
  const totais = new Map()
  const pedidos = pendentes().filter(p => !selecao || selecao.includes(p.numero)).map(pedidoDetalhe).map(p => {
    const faltas = []
    for (const c of estrutura(p.produto).componentes) {
      if (!p.quantidade_a_produzir) continue
      const necessario = arredondar(c.total_para_1_un * p.quantidade_a_produzir)
      const livre = livres.get(c.material) ?? c.saldo_livre
      const falta = arredondar(necessario - livre)
      if (falta > 0) faltas.push({ material: c.material, falta })
      livres.set(c.material, Math.max(0, -falta))
      totais.set(c.material, arredondar((totais.get(c.material) || 0) + necessario))
    }
    return { ...p, situacao: faltas.length ? 'falta_material' : 'atendivel', materiais_em_falta: faltas }
  })
  const materiais = [...totais].sort(([a], [b]) => a.localeCompare(b)).map(([codigo, necessario]) => {
    const restante = arredondar(saldo(codigo) - necessario)
    return { ...material(codigo), necessario, saldo_livre: saldo(codigo), saldo: restante, situacao: situacao(restante, codigo) }
  })
  return { pedidos, materiais, resumo: {
    itens_calculados: materiais.length, itens_em_falta: materiais.filter(m => m.situacao === 'falta').length,
    pedidos_total: pedidos.length, pedidos_atendiveis: pedidos.filter(p => p.situacao === 'atendivel').length,
  } }
}

function linhaDetalhe(linha) {
  const ordens = estado.ordens.filter(o => o.linha === linha.codigo).map(ordemDetalhe)
    .sort((a, b) => a.sequencia_programacao - b.sequencia_programacao)
  const ativas = ordens.filter(ordemAberta)
  const unidades_restantes = soma(ativas, 'quantidade_restante')
  return { ...linha, ordens, ordens_ativas: ativas.length, unidades_restantes,
    carga_dias: Math.ceil(unidades_restantes / linha.capacidade_un_dia),
    etapas: recursos.filter(r => r.linha === linha.codigo).map((r, i) => ({ ...r, recurso: r.codigo, sequencia: i + 1 })),
  }
}

function dashboard() {
  const { pedidos, resumo } = necessidades()
  const ativas = estado.ordens.filter(ordemAberta).map(ordemDetalhe)
  const atrasadas = ativas.filter(o => o.atrasada)
  const fora = ativas.filter(o => o.dias_de_folga < 0)
  const afetados = pedidos.filter(p => p.situacao === 'falta_material')
  const semOrdem = pedidos.filter(p => !p.ordens.length)
  const alerta = (tipo, item, mensagem, detalhe) => ({ tipo, referencia: item.numero, mensagem: item.numero + ' ' + mensagem, detalhe })
  return { data_referencia: referencia, kpis: {
    pedidos_pendentes: pedidos.length, unidades_a_produzir: soma(pedidos, 'quantidade_a_produzir'),
    ordens_em_andamento: ativas.filter(o => o.status === 'em_producao').length, ordens_ativas: ativas.length,
    percentual_produzido: Math.round(100 * soma(ativas, 'quantidade_produzida') / (soma(ativas, 'quantidade_planejada') || 1)),
    ordens_atrasadas: atrasadas.length, ordens_fora_do_prazo: fora.length,
    materiais_em_falta: resumo.itens_em_falta, pedidos_afetados: afetados.length,
  }, alertas: [
    ...atrasadas.map(o => alerta('ordem_atrasada', o, 'está atrasada', 'Conclusão prevista era ' + data(o.data_fim_prevista) + ' · faltam ' + o.quantidade_restante + ' un de ' + o.produto_descricao)),
    ...fora.map(o => alerta('ordem_fora_do_prazo', o, 'termina depois do prazo do pedido', 'Previsto ' + data(o.data_fim_prevista) + ' · prazo de ' + o.pedido + ': ' + data(o.data_entrega_pedido))),
    ...afetados.map(p => alerta('falta_material', p, 'não pode ser atendido com o estoque atual', 'Falta: ' + p.materiais_em_falta.map(m => material(m.material)?.descricao + ' (' + numero(m.falta) + ')').join(', '))),
    ...semOrdem.map(p => alerta('pedido_sem_ordem', p, 'ainda não tem ordem de produção', p.quantidade_a_produzir + ' un de ' + p.produto_descricao + ' para ' + p.cliente)),
  ], carga_linhas: linhas.map(linhaDetalhe).map(l => ({ ...l, linha: l.codigo })) }
}

function proximo(lista, prefixo) {
  const ultimo = Math.max(0, ...lista.map(i => Number(i.numero.split('-').at(-1))))
  return prefixo + '-' + String(ultimo + 1).padStart(4, '0')
}
function criarPedido(dados) {
  const numero = dados.numero || proximo(estado.pedidos, 'PED')
  exigir(/^PED-\d{4}$/.test(numero) && !estado.pedidos.some(p => p.numero === numero), 'Use um número PED-0000 ainda livre.')
  exigir(produto(dados.produto)?.ativo && dados.cliente?.trim() && Number.isInteger(dados.quantidade) && dados.quantidade > 0, 'Preencha os dados do pedido.')
  exigir(dados.data_pedido && dados.data_entrega >= dados.data_pedido, 'A entrega deve ser na data do pedido ou depois.')
  const pedido = { ...dados, numero, status: 'pendente' }
  estado.pedidos.push(pedido)
  return pedidoDetalhe(pedido)
}
const filaDaLinha = (linha, ordem) => estado.ordens.filter(o => o !== ordem && o.linha === linha && ordemAberta(o))
  .sort((a, b) => a.sequencia_programacao - b.sequencia_programacao)
function numerarFila(fila) {
  fila.forEach((ordem, i) => { ordem.sequencia_programacao = i + 1 })
}
function programar(dados, ordem) {
  const campos = { ...ordem, ...dados }
  const p = produto(campos.produto)
  exigir(p?.ativo && buscar(linhas, campos.linha), 'Selecione um produto ativo e uma linha.')
  exigir(campos.data_inicio_prevista && campos.data_fim_prevista >= campos.data_inicio_prevista, 'O fim previsto deve ser na data de início ou depois.')
  const fila = filaDaLinha(campos.linha, ordem)
  if (ordem) {
    const anterior = ordem.linha
    const indice = dados.sequencia_programacao != null ? dados.sequencia_programacao - 1
      : anterior === campos.linha ? ordem.sequencia_programacao - 1 : fila.length
    exigir(ordemAberta(ordem) && Number.isInteger(indice) && indice >= 0 && indice <= fila.length, 'Sequência inválida para esta linha.')
    Object.assign(ordem, dados)
    fila.splice(indice, 0, ordem)
    numerarFila(fila)
    if (anterior !== ordem.linha) numerarFila(filaDaLinha(anterior))
    return ordemDetalhe(ordem)
  }
  exigir(Number.isInteger(campos.quantidade_planejada) && campos.quantidade_planejada >= p.lote_minimo, 'O lote mínimo é de ' + p.lote_minimo + ' unidades.')
  if (campos.pedido) exigir(estado.pedidos.some(p => p.numero === campos.pedido && p.produto === campos.produto), 'O pedido precisa ser do mesmo produto.')
  const nova = { ...dados, numero: proximo(estado.ordens, 'OP'), status: 'planejada', data_emissao: referencia,
    sequencia_programacao: Math.max(0, ...fila.map(o => o.sequencia_programacao)) + 1, quantidade_produzida: 0, quantidade_refugada: 0, data_conclusao: null }
  estado.ordens.push(nova)
  return ordemDetalhe(nova)
}
function apontar(ordem, dados) {
  const q = dados.quantidade_produzida
  exigir(ordemAberta(ordem) && dados.data && Number.isInteger(q) && q > 0 && q <= ordemDetalhe(ordem).quantidade_restante, 'Informe uma quantidade positiva dentro do saldo da ordem.')
  ordem.quantidade_produzida += q
  ordem.quantidade_refugada += dados.quantidade_refugada || 0
  ordem.status = ordem.quantidade_produzida >= ordem.quantidade_planejada ? 'concluida' : 'em_producao'
  if (ordem.status === 'concluida') {
    ordem.data_conclusao = dados.data
    numerarFila(filaDaLinha(ordem.linha))
  }
  estado.apontamentos.push({ ...dados, ordem: ordem.numero, id: Math.max(0, ...estado.apontamentos.map(a => a.id)) + 1 })
  const pedido = estado.pedidos.find(p => p.numero === ordem.pedido)
  if (pedido && ['pendente', 'em_producao'].includes(pedido.status)) pedido.status = pedidoDetalhe(pedido).quantidade_a_produzir ? 'em_producao' : 'atendido'
  return ordemDetalhe(ordem)
}

export function consultar(caminho, metodo, dados) {
  const url = new URL(caminho, 'http://demo.local')
  const [rota, id, acao] = url.pathname.split('/').slice(1).map(decodeURIComponent)
  const filtro = nome => url.searchParams.get(nome)
  const status = item => !filtro('status') || filtro('status').split(',').includes(item.status)
  let resposta
  switch (rota) {
    case 'dashboard': resposta = dashboard(); break
    case 'produtos':
      if (!id) resposta = produtos.filter(p => filtro('ativo') == null || String(p.ativo) === filtro('ativo'))
      else if (acao === 'simulacao') resposta = simular(id, dados.quantidade)
      else if (acao === 'estrutura') resposta = estrutura(id)
      else resposta = produto(id)
      break
    case 'pedidos': {
      if (metodo === 'POST') { resposta = criarPedido(dados); break }
      const situacoes = new Map(necessidades().pedidos.map(p => [p.numero, p.situacao]))
      const lista = estado.pedidos.filter(status).sort(comparar).map(p => ({ ...pedidoDetalhe(p), materiais: situacoes.get(p.numero) }))
      resposta = id ? lista.find(p => p.numero === id) : lista
      break
    }
    case 'materiais': resposta = materiais; break
    case 'estoque':
      if (acao === 'entrada') {
        const item = posicao(id)
        exigir(item && Number.isFinite(dados.quantidade) && dados.quantidade > 0, 'Informe o material e uma quantidade positiva.')
        item.quantidade_disponivel = arredondar(item.quantidade_disponivel + dados.quantidade)
        item.data_atualizacao = referencia
        if (dados.observacao) {
          estado.entradas ??= []
          estado.entradas.push({ material: id, ...dados, data: referencia })
        }
        resposta = { ...item, saldo_livre: saldo(id) }
      } else resposta = estado.estoque.map(item => ({ ...item, saldo_livre: saldo(item.material) }))
      break
    case 'necessidades': resposta = necessidades(dados.pedidos); break
    case 'ordens-producao': {
      const ordem = estado.ordens.find(o => o.numero === id)
      if (!id && metodo === 'POST') resposta = programar(dados)
      else if (!id) resposta = estado.ordens.filter(o => status(o) && (!filtro('linha') || o.linha === filtro('linha'))).map(ordemDetalhe)
      else if (ordem && acao === 'apontamentos') resposta = metodo === 'POST' ? apontar(ordem, dados) : estado.apontamentos.filter(a => a.ordem === id)
      else if (ordem) resposta = metodo === 'PATCH' ? programar(dados, ordem) : ordemDetalhe(ordem)
      break
    }
    case 'linhas-producao': resposta = id ? linhas.filter(l => l.codigo === id).map(linhaDetalhe)[0] : linhas.map(linhaDetalhe); break
  }
  exigir(resposta !== undefined, 'Registro não encontrado.')
  if (metodo !== 'GET') {
    try { localStorage.setItem(armazenamento, JSON.stringify(estado)) } catch { /* Armazenamento indisponível. */ }
  }
  return structuredClone(resposta)
}
