<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from './api.js'
import CabecalhoPagina from './CabecalhoPagina.vue'
import { numero } from './formatos.js'
import { usarRequisicao } from './requisicao.js'

const dados = ref()
const { executar, erro, ocupada } = usarRequisicao()
async function carregar() { dados.value = await executar(() => api('/dashboard')) }
onMounted(carregar)
const descricao = computed(() => dados.value?.data_referencia
  ? 'Situação da fábrica em ' + new Intl.DateTimeFormat('pt-BR', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(new Date(dados.value.data_referencia)) + '.'
  : '')
const indicadores = computed(() => {
  const k = dados.value?.kpis || {}
  return [
    ['Pedidos pendentes', k.pedidos_pendentes, numero(k.unidades_a_produzir) + ' unidades ainda a produzir', 'creme'],
    ['Ordens em andamento', k.ordens_em_andamento, numero(k.ordens_ativas) + ' ordens ativas · ' + numero(k.percentual_produzido) + '% produzido', 'azul'],
    ['Ordens atrasadas', k.ordens_atrasadas, numero(k.ordens_fora_do_prazo) + ' com conclusão após o prazo do pedido', 'vermelho'],
    ['Materiais em falta', k.materiais_em_falta, numero(k.pedidos_afetados) + ' pedido(s) afetado(s)', 'amarelo'],
  ]
})
const cargaMaxima = computed(() => Math.max(1, ...(dados.value?.carga_linhas || []).map(l => l.carga_dias)))
</script>
<template>
  <CabecalhoPagina :descricao="descricao" />
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" type="error" variant="tonal">{{ erro }} <v-btn size="small" @click="carregar">Tentar novamente</v-btn></v-alert>
  <template v-if="dados">
    <div class="indicadores quatro">
      <v-card v-for="[titulo, valor, detalhe, cor] in indicadores" :key="titulo" class="indicador" :class="cor">
        <span>{{ titulo }}</span><strong>{{ numero(valor) }}</strong><small>{{ detalhe }}</small>
      </v-card>
    </div>
    <div class="painel-duplo">
      <v-card class="painel">
        <h2>Precisa de atenção</h2><p>Situações que podem comprometer as entregas</p>
        <p v-if="!dados.alertas?.length">Nenhum alerta no momento.</p>
        <div v-for="alerta in dados.alertas" :key="alerta.tipo + alerta.referencia" class="aviso" :class="{ leve: ['ordem_fora_do_prazo', 'pedido_sem_ordem'].includes(alerta.tipo) }">
          <strong>{{ alerta.mensagem }}</strong><small>{{ alerta.detalhe }}</small>
        </div>
      </v-card>
      <v-card class="painel">
        <h2>Carga das linhas</h2><p>Dias de trabalho para o que falta produzir</p>
        <div v-for="linha in dados.carga_linhas" :key="linha.linha" class="carga">
          <div class="entre"><strong>{{ linha.nome }}</strong><strong>{{ linha.carga_dias }} dias</strong></div>
          <v-progress-linear :model-value="100 * linha.carga_dias / cargaMaxima" color="primary" bg-color="#d4d8de" bg-opacity=".65" height="12" rounded />
          <small>{{ linha.ordens_ativas }} ordem(ns) · capacidade {{ linha.capacidade_un_dia }} un/dia</small>
        </div>
        <router-link class="link" to="/linhas">Ver calendário das linhas →</router-link>
      </v-card>
    </div>
  </template>
</template>
