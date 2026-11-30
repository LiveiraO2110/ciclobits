<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from './api.js'
import { cor, data, dataISO, dia, ordemAberta, situacaoOrdem } from './formatos.js'
import { usarRequisicao } from './requisicao.js'
import CabecalhoPagina from './CabecalhoPagina.vue'

const linhas = ref([])
const hoje = ref('')
const { executar, erro, ocupada } = usarRequisicao()
onMounted(async () => {
  const dados = await executar(() => Promise.all([api('/linhas-producao'), api('/dashboard')]))
  if (dados) {
    linhas.value = dados[0]
    hoje.value = dados[1].data_referencia
  }
})
const comecoDaSemana = valor => valor - (valor + 3) % 7
const inicioProgramacao = computed(() => {
  const datas = linhas.value.flatMap(l => (l.ordens || []).filter(ordemAberta).map(o => o.data_inicio_prevista))
    .concat(hoje.value).filter(Boolean).map(dia).filter(Number.isFinite)
  return datas.length ? comecoDaSemana(Math.min(...datas)) : null
})
function ordens(linha) {
  return (linha.ordens || []).filter(o => o.status !== 'cancelada' &&
    (ordemAberta(o) || inicioProgramacao.value === null || dia(o.data_fim_prevista) >= inicioProgramacao.value))
}
const periodo = computed(() => {
  const dias = linhas.value.flatMap(l => ordens(l).flatMap(o => [o.data_inicio_prevista, o.data_fim_prevista, o.data_entrega_pedido]))
    .concat(hoje.value).filter(Boolean).map(dia).filter(Number.isFinite)
  if (!dias.length) return { inicio: 0, total: 14, marcas: [] }
  const inicio = inicioProgramacao.value ?? comecoDaSemana(Math.min(...dias))
  const total = Math.max(14, Math.ceil((Math.max(...dias) - inicio + 1) / 7) * 7)
  const passo = Math.max(7, Math.ceil(total / 70) * 7)
  const marcas = Array.from({ length: Math.ceil(total / passo) }, (_, i) => dataISO(inicio + i * passo))
  return { inicio, total, marcas }
})
function posicao(valor) { return Math.max(0, 100 * (dia(valor) - periodo.value.inicio) / periodo.value.total) }
function barra(o) {
  return { left: posicao(o.data_inicio_prevista) + '%', width: (posicao(o.data_fim_prevista) - posicao(o.data_inicio_prevista) + 100 / periodo.value.total) + '%' }
}
</script>

<template>
  <CabecalhoPagina />
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" type="error" variant="tonal" class="erro">{{ erro }}</v-alert>
  <div class="legenda"><span><i class="cinza"></i> Planejada</span><span><i class="azul"></i> Em andamento</span><span><i class="vermelho"></i> Atrasada</span><span><i class="verde"></i> Concluída</span><span><i class="prazo"></i> Prazo de entrega</span><span><i class="hoje"></i> Hoje</span></div>
  <v-card v-for="linha in linhas" :key="linha.codigo" class="painel painel-linha">
    <div class="entre topo-painel">
      <div><h2>{{ linha.nome }}</h2><small>{{ linha.responsavel }} · {{ linha.capacidade_un_dia }} un/dia</small></div>
      <div class="metricas-linha"><span><small>Ordens ativas</small><strong>{{ linha.ordens_ativas }}</strong></span><span><small>Unid. restantes</small><strong>{{ linha.unidades_restantes }}</strong></span><span><small>Carga</small><strong>{{ linha.carga_dias }} dias</strong></span></div>
    </div>
    <div class="etapas"><span v-for="etapa in linha.etapas" :key="etapa.sequencia"><b>{{ etapa.sequencia }}</b>{{ etapa.descricao }}</span></div>
    <div v-if="ordens(linha).length" class="calendario-scroll">
      <div class="calendario">
        <div class="calendario-eixo"><span></span><div class="trilha-eixo">
          <small v-for="marca in periodo.marcas" :key="marca" :style="{ left: posicao(marca) + '%' }">{{ data(marca).slice(0, 5) }}</small>
          <strong v-if="hoje" class="marcador hoje" :style="{ left: posicao(hoje) + '%' }">Hoje</strong>
        </div></div>
        <div v-for="o in ordens(linha)" :key="o.numero" class="calendario-fila">
          <router-link :to="{ path: '/ordens', query: { ordem: o.numero } }"><strong>{{ o.numero }}</strong><small>{{ o.produto_descricao || o.produto }}</small></router-link>
          <div class="trilha">
            <div class="intervalo" :class="cor(situacaoOrdem(o))" :style="barra(o)" :title="data(o.data_inicio_prevista) + ' → ' + data(o.data_fim_prevista)">
              <i :style="{ width: o.percentual_produzido + '%' }"></i><strong>{{ o.quantidade_produzida }}/{{ o.quantidade_planejada }} · {{ o.percentual_produzido }}%</strong>
            </div>
            <i v-if="hoje" class="marcador hoje" :style="{ left: posicao(hoje) + '%' }"></i>
            <i v-if="o.data_entrega_pedido" class="marcador prazo" :style="{ left: posicao(o.data_entrega_pedido) + '%' }" :title="'Prazo ' + data(o.data_entrega_pedido)"></i>
          </div>
        </div>
      </div>
    </div>
    <p v-else>Nenhuma ordem programada.</p>
  </v-card>
</template>
