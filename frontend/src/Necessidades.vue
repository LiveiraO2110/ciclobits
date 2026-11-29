<script setup>
import { computed, onMounted, ref } from 'vue'
import { api, chave, demonstracao } from './api.js'
import { data, numero, unidade } from './formatos.js'
import { usarRequisicao } from './requisicao.js'
import CabecalhoPagina from './CabecalhoPagina.vue'
import Etiqueta from './Etiqueta.vue'
import Filtros from './Filtros.vue'
import Janela from './Janela.vue'

const pedidos = ref([])
const materiais = ref([])
const selecao = ref([])
const resultado = ref()
const filtro = ref('todos')
const aberta = ref(false)
const form = ref({})
const tela = usarRequisicao()
const gravacao = usarRequisicao()
const { erro, ocupada } = tela
const resumo = computed(() => resultado.value?.resumo || {})
const situacoes = computed(() => new Map((resultado.value?.pedidos || []).map(p => [p.numero, p.situacao])))
const exibidos = computed(() => (resultado.value?.materiais || []).filter(m => filtro.value === 'todos' || m.situacao === 'falta'))
const opcoes = [{ valor: 'todos', texto: 'Todos' }, { valor: 'falta', texto: 'Só faltas' }]
async function calcular() {
  if (!selecao.value.length) { resultado.value = undefined; return }
  const calculo = await tela.executar(() => api('/necessidades/calcular', 'POST', { pedidos: [...selecao.value] }))
  if (calculo) resultado.value = calculo
}
onMounted(async () => {
  const lista = await tela.executar(() => api('/pedidos?status=pendente,em_producao'))
  if (!lista) return
  pedidos.value = lista
  selecao.value = lista.map(p => p.numero)
  await calcular()
})
async function abrir() {
  const lista = await tela.executar(() => api('/materiais'))
  if (!lista) return
  materiais.value = lista
  form.value = { material: '', quantidade: null, observacao: '' }
  gravacao.erro.value = ''
  aberta.value = true
}
async function adicionar() {
  const { material, quantidade, observacao } = form.value
  if (await gravacao.executar(() => api('/estoque/' + chave(material) + '/entrada', 'POST', { quantidade, ...(demonstracao && observacao ? { observacao } : {}) }))) {
    aberta.value = false
    await calcular()
  }
}
</script>
<template>
  <CabecalhoPagina><v-btn color="primary" class="adicionar-estoque" @click="abrir">+ Adicionar estoque</v-btn></CabecalhoPagina>
  <v-progress-linear v-if="ocupada" indeterminate color="primary" />
  <v-alert v-if="erro" class="erro" type="error" variant="tonal">{{ erro }}</v-alert>
  <div class="indicadores">
    <v-card class="indicador"><span>Itens calculados</span><strong>{{ numero(resumo.itens_calculados || 0) }}</strong><small>a partir de {{ resumo.pedidos_total || 0 }} pedido(s)</small></v-card>
    <v-card class="indicador"><span>Itens em falta</span><strong class="texto-vermelho">{{ numero(resumo.itens_em_falta || 0) }}</strong><small>saldo negativo após atender os pedidos</small></v-card>
    <v-card class="indicador"><span>Pedidos atendíveis</span><strong class="texto-azul">{{ resumo.pedidos_atendiveis || 0 }}/{{ resumo.pedidos_total || 0 }}</strong><small>reservando pelo prazo mais próximo</small></v-card>
  </div>
  <div class="grade-necessidades">
    <v-card class="painel">
      <h2>Produtos selecionados</h2><p>Marque os produtos que deseja calcular</p>
      <label v-for="p in pedidos" :key="p.numero" class="pedido-check">
        <input v-model="selecao" type="checkbox" :value="p.numero">
        <span><strong>{{ p.numero }}</strong> <Etiqueta v-if="situacoes.get(p.numero) || p.materiais" :valor="situacoes.get(p.numero) || p.materiais" /><small>{{ p.quantidade_a_produzir }} × {{ p.produto_descricao || p.produto }} · {{ data(p.data_entrega) }}</small></span>
      </label>
      <v-btn color="primary" block class="botao-calculo" :disabled="ocupada" @click="calcular">Fazer cálculo</v-btn>
    </v-card>
    <v-card class="painel">
      <div class="entre topo-painel"><h2>Necessidade × estoque</h2><Filtros v-model="filtro" :opcoes="opcoes" /></div>
      <v-table class="tabela">
        <thead><tr><th>Código</th><th>Material</th><th>Necessário</th><th>Em estoque</th><th>Saldo</th><th>Situação</th></tr></thead>
        <tbody>
          <tr v-for="m in exibidos" :key="m.codigo">
            <td><strong>{{ m.codigo }}</strong></td><td>{{ m.descricao }} ({{ unidade(m.unidade_medida) }})</td>
            <td>{{ numero(m.necessario) }}</td><td>{{ numero(m.saldo_livre) }}</td>
            <td><strong :class="m.saldo < 0 ? 'texto-vermelho' : 'texto-verde'">{{ m.saldo > 0 ? '+' : '' }}{{ numero(m.saldo) }}</strong></td>
            <td><Etiqueta v-if="m.situacao === 'falta'" valor="falta">Faltam {{ numero(-m.saldo) }}</Etiqueta><Etiqueta v-else :valor="m.situacao" /></td>
          </tr>
          <tr v-if="!exibidos.length && !ocupada"><td colspan="6">{{ resultado ? 'Nenhum material para este filtro.' : 'Selecione pedidos para calcular.' }}</td></tr>
        </tbody>
      </v-table>
    </v-card>
  </div>
  <Janela v-model="aberta" titulo="Adicionar estoque" descricao="Selecione o material que entrou no estoque e informe a quantidade recebida." :largura="560" confirmar="Adicionar" :erro="gravacao.erro.value" :ocupada="gravacao.ocupada.value" @confirmar="adicionar">
    <div class="formulario">
      <label class="linha-inteira">Material <select v-model="form.material" required><option value="" disabled>Selecione um material</option><option v-for="m in materiais" :key="m.codigo" :value="m.codigo">{{ m.codigo }} · {{ m.descricao }} ({{ unidade(m.unidade_medida) }})</option></select></label>
      <label>Quantidade recebida <input v-model.number="form.quantidade" type="number" min="0.000001" step="any" placeholder="Informe a quantidade" required></label>
      <label v-if="demonstracao">Observação (opcional) <input v-model.trim="form.observacao" placeholder="Ex.: recebimento de compra"></label>
    </div>
    <small>Ao confirmar, a quantidade será somada ao saldo disponível e as necessidades serão recalculadas.</small>
  </Janela>
</template>
