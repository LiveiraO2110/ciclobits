<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, chave } from './api.js'
import { data, dia, dataISO, ordemAberta, podeGerarOrdem, situacaoOrdem } from './formatos.js'
import { usarRequisicao } from './requisicao.js'
import CabecalhoPagina from './CabecalhoPagina.vue'
import Etiqueta from './Etiqueta.vue'
import Filtros from './Filtros.vue'
import Janela from './Janela.vue'

const rota = useRoute()
const roteador = useRouter()
const ordens = ref([])
const linhas = ref([])
const produtos = ref([])
const pedidos = ref([])
const referencia = ref('')
const filtro = ref('')
const aberta = ref(false)
const modo = ref('')
const atual = ref(null)
const pedidoOrigem = ref(null)
const form = ref({})
const tela = usarRequisicao()
const gravacao = usarRequisicao()
const { erro, ocupada } = tela
const prioridades = [{ valor: 'alta', texto: 'Alta' }, { valor: 'normal', texto: 'Média' }, { valor: 'baixa', texto: 'Baixa' }]
const opcoes = computed(() => [{ valor: '', texto: 'Todas as linhas' }, ...linhas.value.map(l => ({ valor: l.codigo, texto: l.codigo }))])
const exibidas = computed(() => ordens.value
  .filter(o => !filtro.value || o.linha === filtro.value)
  .slice().sort((a, b) => Number(ordemAberta(b)) - Number(ordemAberta(a)) || a.linha.localeCompare(b.linha) || a.sequencia_programacao - b.sequencia_programacao))
const produto = computed(() => produtos.value.find(p => p.codigo === form.value.produto))
const linha = computed(() => linhas.value.find(l => l.codigo === form.value.linha))
const vinculaveis = computed(() => pedidos.value.filter(p => p.produto === form.value.produto))
const titulos = { criar: 'Nova ordem de produção', editar: 'Editar programação', apontar: 'Apontar produção' }
const acoes = { criar: 'Criar ordem', editar: 'Salvar programação', apontar: 'Registrar apontamento' }
const descricao = computed(() => modo.value === 'criar' ? 'Autoriza a fabricação de um produto em uma linha, num período'
  : modo.value === 'apontar' ? 'Registre as unidades prontas desta ordem'
    : [atual.value?.produto_descricao, atual.value?.pedido, atual.value?.cliente].filter(Boolean).join(' · '))
const duracao = computed(() => linha.value?.capacidade_un_dia && form.value.quantidade_planejada > 0
  ? Math.ceil(form.value.quantidade_planejada / linha.value.capacidade_un_dia) : 0)
const folga = computed(() => atual.value?.data_entrega_pedido && form.value.data_fim_prevista
  ? dia(atual.value.data_entrega_pedido) - dia(form.value.data_fim_prevista) : null)
function fila(codigo) {
  return ordens.value.filter(o => o.linha === codigo && ordemAberta(o)).sort((a, b) => a.sequencia_programacao - b.sequencia_programacao)
}
function vizinha(ordem, direcao) {
  const lista = fila(ordem.linha)
  return lista[lista.indexOf(ordem) + direcao]
}
async function carregar() {
  const dados = await tela.executar(() => Promise.all([api('/ordens-producao'), api('/linhas-producao')]))
  if (dados) [ordens.value, linhas.value] = dados
}
onMounted(async () => {
  await carregar()
  if (typeof rota.query.gerar === 'string') {
    const numero = rota.query.gerar
    const { gerar, ...query } = rota.query
    await roteador.replace({ query })
    await nova(numero)
  }
})

function iniciar(tipo, ordem = null) {
  modo.value = tipo
  atual.value = ordem
  gravacao.erro.value = ''
  aberta.value = true
}
async function referenciaSistema() {
  if (!referencia.value) referencia.value = (await api('/dashboard')).data_referencia
  if (!referencia.value) throw new Error('A data de referência do sistema está indisponível.')
  return referencia.value
}
async function nova(numeroPedido = '') {
  const dados = await tela.executar(() => Promise.all([api('/produtos?ativo=true'), api('/pedidos?status=aceito&atendivel=true'), referenciaSistema()]))
  if (!dados) return
  produtos.value = dados[0].filter(p => p.ativo !== false)
  pedidos.value = dados[1]
  const pedido = pedidos.value.find(p => p.numero === numeroPedido)
  const p = numeroPedido ? produtos.value.find(p => p.codigo === pedido?.produto) : produtos.value[0]
  if (numeroPedido && (!pedido || !p || !podeGerarOrdem(pedido))) {
    erro.value = 'Este pedido não está disponível para gerar uma ordem de produção.'
    return
  }
  pedidoOrigem.value = pedido || null
  form.value = { produto: p?.codigo || '', pedido: pedido?.numero || '',
    quantidade_planejada: Math.max(p?.lote_minimo || 1, pedido?.quantidade_a_produzir || 0),
    linha: p?.linha || linhas.value[0]?.codigo || '', prioridade: pedido?.prioridade || 'normal',
    data_inicio_prevista: dados[2], data_fim_prevista: dados[2], observacao: '' }
  sugerirFim()
  iniciar('criar')
}
function trocarProduto() {
  form.value.pedido = ''
  if (!produto.value) return
  form.value.linha = produto.value.linha || form.value.linha
  form.value.quantidade_planejada = produto.value.lote_minimo
  sugerirFim()
}
function sugerirFim() {
  if (form.value.data_inicio_prevista && duracao.value) form.value.data_fim_prevista = dataISO(dia(form.value.data_inicio_prevista) + duracao.value - 1)
}
function editar(ordem) {
  const { prioridade, linha, sequencia_programacao, data_inicio_prevista, data_fim_prevista } = ordem
  form.value = { prioridade, linha, sequencia_programacao, data_inicio_prevista, data_fim_prevista }
  iniciar('editar', ordem)
}
async function abrirApontamento(ordem) {
  const data = await tela.executar(referenciaSistema)
  if (!data) return
  form.value = { data, quantidade_produzida: null, quantidade_refugada: 0 }
  iniciar('apontar', ordem)
}
async function movimentar(ordem, direcao) {
  const alvo = vizinha(ordem, direcao)
  if (!alvo || ocupada.value) return
  if (await tela.executar(() => api('/ordens-producao/' + chave(ordem.numero), 'PATCH', { sequencia_programacao: alvo.sequencia_programacao }))) await carregar()
}
async function confirmar() {
  const dados = { ...form.value }
  if (modo.value === 'criar') {
    dados.pedido ||= null
    dados.observacao ||= null
  }
  const url = '/ordens-producao' + (atual.value ? '/' + chave(atual.value.numero) : '') + (modo.value === 'apontar' ? '/apontamentos' : '')
  if (await gravacao.executar(() => api(url, modo.value === 'editar' ? 'PATCH' : 'POST', dados))) {
    aberta.value = false
    await carregar()
  }
}
watch(() => [rota.query.ordem, ordens.value], async ([numero]) => {
  if (typeof numero !== 'string') return
  const ordem = ordens.value.find(o => o.numero === numero)
  if (!ordem) return
  filtro.value = ordem.linha
})
</script>

<template>
  <CabecalhoPagina><v-btn color="primary" @click="nova()">+ Nova ordem</v-btn></CabecalhoPagina>
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" class="erro" type="error" variant="tonal">{{ erro }}</v-alert>
  <v-card class="painel painel-ordens">
    <Filtros v-model="filtro" :opcoes="opcoes" />
    <v-table class="tabela">
      <thead><tr><th>Seq.</th><th>Ordem</th><th>Produto</th><th>Prioridade</th><th>Programação</th><th>Plan. / prod. / rest.</th><th>Progresso</th><th>Situação</th><th>Ações</th></tr></thead>
      <tbody>
        <tr v-for="o in exibidas" :key="o.numero" :class="{ destacada: rota.query.ordem === o.numero }">
          <td>{{ ordemAberta(o) ? o.sequencia_programacao : '—' }}</td>
          <td><button v-if="ordemAberta(o)" class="ordem-link" type="button" :aria-label="'Editar programação de ' + o.numero" @click="editar(o)">{{ o.numero }}</button><strong v-else>{{ o.numero }}</strong><small>{{ [o.pedido, o.cliente].filter(Boolean).join(' · ') || 'Ordem para estoque' }}</small></td>
          <td>{{ o.produto_descricao || o.produto }}<small>{{ o.produto }} · {{ o.linha }}</small></td>
          <td><Etiqueta :valor="o.prioridade" /></td>
          <td><button v-if="ordemAberta(o)" type="button" class="programacao-link" :aria-label="'Editar programação de ' + o.numero" @click="editar(o)">{{ data(o.data_inicio_prevista) }} → {{ data(o.data_fim_prevista) }}</button><span v-else>{{ data(o.data_inicio_prevista) }} → {{ data(o.data_fim_prevista) }}</span><small v-if="o.data_entrega_pedido">Entrega {{ data(o.data_entrega_pedido) }}</small></td>
          <td>{{ o.quantidade_planejada }} / {{ o.quantidade_produzida }} / <strong>{{ o.quantidade_restante }}</strong></td>
          <td><div class="progresso"><v-progress-linear :model-value="o.percentual_produzido" :color="o.status === 'concluida' ? '#22c55e' : '#2563eb'" bg-color="#cbd0d7" bg-opacity=".6" height="8" rounded /><strong>{{ o.percentual_produzido }}%</strong></div></td>
          <td><Etiqueta :valor="situacaoOrdem(o)" /></td>
          <td><div v-if="ordemAberta(o)" class="acoes-ordem">
            <button class="seta" type="button" :disabled="ocupada || !vizinha(o, -1)" :aria-label="'Subir ' + o.numero" @click="movimentar(o, -1)">▲</button>
            <button class="seta" type="button" :disabled="ocupada || !vizinha(o, 1)" :aria-label="'Descer ' + o.numero" @click="movimentar(o, 1)">▼</button>
            <v-btn color="primary" size="small" height="26" :disabled="o.quantidade_restante <= 0" @click="abrirApontamento(o)">Apontar produção</v-btn>
          </div><span v-else>—</span></td>
        </tr>
        <tr v-if="!exibidas.length && !ocupada"><td colspan="9">Nenhuma ordem para esta linha.</td></tr>
      </tbody>
    </v-table>
  </v-card>

  <Janela v-model="aberta" :titulo="titulos[modo] + (modo === 'editar' ? ' · ' + atual.numero : '')" :descricao="descricao" :largura="modo === 'apontar' ? 560 : 680" :confirmar="acoes[modo]" :erro="gravacao.erro.value" :ocupada="gravacao.ocupada.value" @confirmar="confirmar">
    <template v-if="modo === 'apontar'">
      <div class="resumo-ordem">
        <div class="entre"><strong>{{ atual.numero }} · {{ atual.produto_descricao }} {{ atual.linha }}</strong><Etiqueta :valor="situacaoOrdem(atual)" /></div>
        <small>{{ [atual.pedido, atual.cliente, atual.data_entrega_pedido && 'entrega ' + data(atual.data_entrega_pedido)].filter(Boolean).join(' · ') }}</small>
        <v-progress-linear :model-value="atual.percentual_produzido" color="primary" height="10" rounded />
        <small>Planejado {{ atual.quantidade_planejada }} · Produzido {{ atual.quantidade_produzida }} · Restante {{ atual.quantidade_restante }} · {{ atual.percentual_produzido }}%</small>
      </div>
      <label class="campo">Quantidade produzida agora <input v-model.number="form.quantidade_produzida" type="number" min="1" :max="atual.quantidade_restante" required><small>Máximo permitido: {{ atual.quantidade_restante }} un (restante)</small></label>
    </template>

    <div v-else class="formulario">
      <template v-if="modo === 'criar'">
        <label>Produto <select v-model="form.produto" :disabled="!!pedidoOrigem" required @change="trocarProduto"><option value="" disabled>Selecione um produto</option><option v-for="p in produtos" :key="p.codigo" :value="p.codigo">{{ p.descricao }} · {{ p.codigo }}</option></select></label>
        <label>{{ pedidoOrigem ? 'Pedido vinculado' : 'Pedido vinculado (opcional)' }} <select v-model="form.pedido" :disabled="!!pedidoOrigem"><option value="">Nenhum — ordem para estoque</option><option v-for="p in vinculaveis" :key="p.numero" :value="p.numero">{{ p.numero }} · {{ p.cliente }}</option></select></label>
        <label>Quantidade planejada <input v-model.number="form.quantidade_planejada" type="number" :min="produto?.lote_minimo || 1" required @input="sugerirFim"><small v-if="produto">Lote mínimo: {{ produto.lote_minimo }} un</small></label>
      </template>
      <div v-if="modo === 'editar'" class="campo linha-inteira">Prioridade<Filtros v-model="form.prioridade" :opcoes="prioridades" /></div>
      <label>Linha de produção <select v-model="form.linha" required @change="modo === 'criar' ? sugerirFim() : form.sequencia_programacao = fila(form.linha).length + 1"><option value="" disabled>Selecione uma linha</option><option v-for="l in linhas" :key="l.codigo" :value="l.codigo">{{ l.nome }}</option></select></label>
      <label v-if="modo === 'editar'">Sequência na linha <input v-model.number="form.sequencia_programacao" type="number" min="1" :max="fila(form.linha).length + (form.linha === atual.linha ? 0 : 1)" required><small>Também pode ser alterada com ▲ ▼ na lista</small></label>
      <div v-if="modo === 'criar'" class="campo linha-inteira">Prioridade<Filtros v-model="form.prioridade" :opcoes="prioridades" /></div>
      <label>Início previsto <input v-model="form.data_inicio_prevista" type="date" required @change="modo === 'criar' && sugerirFim()"></label>
      <label>Fim previsto <input v-model="form.data_fim_prevista" type="date" :min="form.data_inicio_prevista" required><small v-if="modo === 'criar' && duracao">{{ form.quantidade_planejada }} un ÷ {{ linha.capacidade_un_dia }} un/dia ≈ {{ duracao }} dias</small></label>
      <label v-if="modo === 'criar'" class="linha-inteira">Observação (opcional) <input v-model.trim="form.observacao" placeholder="Ex.: reposição de estoque de segurança"></label>
    </div>
    <p v-if="modo === 'editar' && folga != null" class="nota" :class="{ positiva: folga >= 0 }">{{ folga === 0 ? 'Termina no prazo do pedido' : 'Termina ' + Math.abs(folga) + ' dia(s) ' + (folga > 0 ? 'antes' : 'depois') + ' do prazo do pedido' }} ({{ data(atual.data_entrega_pedido) }}).</p>
  </Janela>
</template>
