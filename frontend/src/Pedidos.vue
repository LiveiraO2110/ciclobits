<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from './api.js'
import { data, numero, podeGerarOrdem, situacaoOrdem } from './formatos.js'
import { usarRequisicao } from './requisicao.js'
import CabecalhoPagina from './CabecalhoPagina.vue'
import Etiqueta from './Etiqueta.vue'
import Filtros from './Filtros.vue'
import Janela from './Janela.vue'

const pedidos = ref([])
const produtos = ref([])
const filtro = ref('pendentes')
const aberta = ref(false)
const form = ref({})
const painel = usarRequisicao()
const gravacao = usarRequisicao()
const { erro, ocupada } = painel
const opcoes = [{ valor: 'pendentes', texto: 'Pendentes' }, { valor: 'atendido', texto: 'Entregues' }, { valor: 'todos', texto: 'Todos' }]
const exibidos = computed(() => pedidos.value.filter(p => filtro.value === 'todos' || (filtro.value === 'pendentes' ? ['aceito', 'pendente', 'em_producao'].includes(p.status) : p.status === filtro.value)))
async function carregar() {
  const lista = await painel.executar(() => api('/pedidos'))
  if (lista) pedidos.value = [...lista].sort((a, b) => a.data_entrega.localeCompare(b.data_entrega))
}
onMounted(carregar)
async function abrir() {
  form.value = { numero: '', cliente: '', produto: '', quantidade: null, data_pedido: '', data_entrega: '', prioridade: 'normal', status: 'aceito' }
  const dados = await painel.executar(() => api('/produtos?ativo=true'))
  if (!dados) return
  produtos.value = dados.filter(p => p.ativo !== false)
  gravacao.erro.value = ''
  aberta.value = true
}
async function criar() {
  const dados = { ...form.value, cliente: form.value.cliente.trim() }
  if (!dados.numero) delete dados.numero
  if (dados.data_entrega < dados.data_pedido || !dados.cliente) {
    gravacao.erro.value = 'Informe o cliente e uma data de entrega igual ou posterior à data do pedido.'
    return
  }
  if (await gravacao.executar(() => api('/pedidos', 'POST', dados))) {
    aberta.value = false
    await carregar()
  }
}
</script>
<template>
  <CabecalhoPagina><v-btn color="primary" @click="abrir">+ Criar pedido</v-btn></CabecalhoPagina>
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" class="erro" type="error" variant="tonal">{{ erro }}</v-alert>
  <v-card class="painel faixa-filtros"><Filtros v-model="filtro" :opcoes="opcoes" /></v-card>
  <v-table class="tabela transparente pedidos-tabela">
    <thead><tr><th>Pedido</th><th>Cliente</th><th>Produto</th><th>Qtd.</th><th>Produzido</th><th>Prazo de entrega</th><th>Materiais</th><th>Ordem de produção</th></tr></thead>
    <tbody>
      <tr v-for="p in exibidos" :key="p.numero">
        <td><strong>{{ p.numero }}</strong></td><td>{{ p.cliente }}</td><td>{{ p.produto_descricao || p.produto }}<small>{{ p.produto }}</small></td>
        <td>{{ numero(p.quantidade) }}</td><td>{{ numero(p.quantidade_produzida) }}</td>
        <td>{{ data(p.data_entrega) }}<small v-if="p.dias_para_entrega != null">{{ p.dias_para_entrega < 0 ? 'há ' : 'em ' }}{{ Math.abs(p.dias_para_entrega) }} dia(s)</small></td>
        <td><Etiqueta v-if="p.materiais" :valor="p.materiais" /><span v-else>—</span></td>
        <td class="ordens-pedido">
          <router-link v-for="o in p.ordens" :key="o.numero" class="ordem-vinculada" :to="{ path: '/ordens', query: { ordem: o.numero } }"><strong>{{ o.numero }}</strong><Etiqueta :valor="situacaoOrdem(o)" /></router-link>
          <v-btn v-if="podeGerarOrdem(p)" color="primary" variant="outlined" :to="{ path: '/ordens', query: { gerar: p.numero } }">Gerar ordem</v-btn>
        </td>
      </tr>
      <tr v-if="!exibidos.length && !ocupada"><td colspan="8">Nenhum pedido para este filtro.</td></tr>
    </tbody>
  </v-table>
  <Janela v-model="aberta" titulo="Criar pedido" descricao="Preencha os dados para cadastrar um novo pedido de cliente." :largura="760" confirmar="Criar pedido" :erro="gravacao.erro.value" :ocupada="gravacao.ocupada.value" @confirmar="criar">
    <div class="formulario">
      <label>Número do pedido <input v-model.trim="form.numero" placeholder="PED-0000" pattern="PED-[0-9]{4}"></label>
      <label>Cliente * <input v-model.trim="form.cliente" placeholder="Digite o nome do cliente" required></label>
      <label>Produto * <select v-model="form.produto" required><option value="" disabled>Selecione um produto ativo</option><option v-for="p in produtos" :key="p.codigo" :value="p.codigo">{{ p.descricao }} · {{ p.codigo }}</option></select></label>
      <label>Quantidade * <input v-model.number="form.quantidade" type="number" min="1" placeholder="Ex.: 100" required></label>
      <label>Data do pedido * <input v-model="form.data_pedido" type="date" required></label>
      <label>Data de entrega * <input v-model="form.data_entrega" :min="form.data_pedido" type="date" required></label>
      <label>Prioridade * <select v-model="form.prioridade"><option value="normal">Normal</option><option value="alta">Alta</option><option value="baixa">Baixa</option></select></label>
      <label>Status * <select v-model="form.status" disabled><option value="aceito">Aceito</option></select></label>
    </div>
    <p class="nota">Cada pedido está vinculado a um único produto. O status inicial será Pendente.</p>
  </Janela>
</template>
