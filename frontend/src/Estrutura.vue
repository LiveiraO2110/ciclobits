<script setup>
import { onMounted, ref, watch } from 'vue'
import { api, chave } from './api.js'
import { numero, unidade } from './formatos.js'
import { usarRequisicao } from './requisicao.js'
import CabecalhoPagina from './CabecalhoPagina.vue'
import Etiqueta from './Etiqueta.vue'
import Janela from './Janela.vue'

const produtos = ref([])
const codigo = ref('')
const estrutura = ref()
const aberta = ref(false)
const quantidade = ref(25)
const resultado = ref()
const tela = usarRequisicao()
const simulacao = usarRequisicao()
const { erro, ocupada } = tela
onMounted(async () => {
  const lista = await tela.executar(() => api('/produtos?ativo=true'))
  if (!lista) return
  produtos.value = lista.filter(p => p.ativo !== false)
  codigo.value = produtos.value[0]?.codigo || ''
})
watch(codigo, async atual => {
  estrutura.value = undefined
  const dados = await tela.executar(() => api('/produtos/' + chave(atual) + '/estrutura'))
  if (dados && codigo.value === atual) estrutura.value = dados
})
watch([aberta, quantidade], ([visivel, qtd], _, limpar) => {
  if (!visivel) return
  resultado.value = undefined
  simulacao.erro.value = ''
  if (!Number.isInteger(qtd) || qtd <= 0) return
  let ativo = true
  const timer = setTimeout(async () => {
    const dados = await simulacao.executar(() => api('/produtos/' + chave(codigo.value) + '/simulacao', 'POST', { quantidade: qtd }))
    if (ativo) resultado.value = dados
  }, 180)
  limpar(() => { ativo = false; clearTimeout(timer) })
})
</script>
<template>
  <CabecalhoPagina />
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" type="error" variant="tonal" class="erro">{{ erro }}</v-alert>
  <div class="produtos">
    <button v-for="p in produtos" :key="p.codigo" type="button" :class="{ ativo: codigo === p.codigo }" :aria-pressed="codigo === p.codigo" @click="codigo = p.codigo">
      <strong>{{ p.descricao }}</strong><small>{{ p.codigo }} · {{ p.categoria }}</small>
    </button>
  </div>
  <p v-if="!produtos.length && !ocupada && !erro">Nenhum produto ativo encontrado.</p>
  <v-card v-if="estrutura" class="painel">
    <div class="entre topo-painel">
      <div><h2>{{ estrutura.produto.descricao }} <Etiqueta v-if="estrutura.produto.categoria" :valor="estrutura.produto.categoria" /></h2>
        <p>{{ estrutura.produto.descricao_detalhada }}</p>
        <small>{{ estrutura.total_componentes ?? estrutura.componentes.length }} itens<span v-if="estrutura.produto.tempo_total_min != null"> · montagem de ~{{ estrutura.produto.tempo_total_min }} min por unidade</span></small>
      </div>
      <v-btn variant="outlined" color="primary" @click="aberta = true">Simular quantidade</v-btn>
    </div>
    <v-table class="tabela">
      <thead><tr><th>Código</th><th>Componente / material</th><th>Por unidade</th><th>Total p/ 1 un</th><th>Em estoque</th><th>Também usado em</th></tr></thead>
      <tbody><tr v-for="c in estrutura.componentes" :key="c.material">
        <td><strong>{{ c.material }}</strong></td><td>{{ c.descricao }}</td><td>{{ numero(c.quantidade) }} {{ unidade(c.unidade_medida) }}</td><td>{{ numero(c.total_para_1_un) }}</td><td>{{ numero(c.saldo_livre) }}</td><td><small>{{ c.tambem_usado_em?.join(' · ') || 'Exclusivo' }}</small></td>
      </tr></tbody>
    </v-table>
  </v-card>
  <Janela v-if="estrutura" v-model="aberta" titulo="Simular quantidade" :descricao="estrutura.produto.descricao + ' · ' + codigo + ' — quanto material uma produção exigiria'" :largura="780" :erro="simulacao.erro.value">
    <div class="formulario">
      <label>Quantidade a produzir <input v-model.number="quantidade" type="number" min="1" step="1"><small>Lote mínimo do produto: {{ estrutura.produto.lote_minimo }} un</small></label>
      <div class="campo">Atalhos <div class="filtros"><v-btn v-for="q in [10, 25, 50, 100]" :key="q" variant="outlined" height="34" :class="{ selecionado: quantidade === q }" @click="quantidade = q">{{ q }}</v-btn></div></div>
    </div>
    <v-progress-linear v-if="simulacao.ocupada.value" indeterminate color="primary" />
    <template v-if="resultado">
      <v-table class="tabela simulacao">
        <thead><tr><th>Componente</th><th>Por unidade</th><th>Necessário</th><th>Estoque</th><th>Situação</th></tr></thead>
        <tbody><tr v-for="c in resultado.componentes" :key="c.material">
          <td>{{ c.descricao }}</td><td>{{ numero(c.quantidade_por_unidade) }} {{ unidade(c.unidade_medida) }}</td><td><strong>{{ numero(c.necessario) }}</strong></td><td>{{ numero(c.saldo_livre) }}</td><td><Etiqueta :valor="c.situacao" /></td>
        </tr></tbody>
      </v-table>
      <small>{{ resultado.componentes.length }} itens. Necessário = quantidade × componente × (1 + perda % ÷ 100).</small>
      <p class="nota" :class="{ positiva: resultado.sem_faltas }">{{ resultado.sem_faltas ? 'O estoque atual cobre a produção de ' + quantidade + ' un sem faltas.' : 'O estoque atual não cobre todos os componentes.' }}</p>
      <p v-if="resultado.abaixo_lote_minimo" class="nota">A quantidade está abaixo do lote mínimo do produto.</p>
    </template>
  </Janela>
</template>
