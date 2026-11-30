import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createVuetify } from 'vuetify'
import { VAlert, VApp, VBtn, VCard, VDialog, VMain, VProgressLinear, VTable } from 'vuetify/components'
import 'vuetify/styles'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/inter/700.css'
import '@fontsource/inter/800.css'
import App from './App.vue'
import './estilo.css'

const paginas = [
  ['/', 'Visão geral', 'Visão geral do PCP', '', () => import('./Visao.vue')],
  ['/pedidos', 'Pedidos', 'Pedidos', 'Tudo o que os clientes encomendaram, ordenado pelo prazo de entrega.', () => import('./Pedidos.vue')],
  ['/estrutura', 'Estrutura do produto', 'Estrutura do produto', 'Do que cada modelo é feito e quanto de cada componente vai em uma unidade.', () => import('./Estrutura.vue')],
  ['/necessidades', 'Necessidades e estoque', 'Necessidades e estoque', 'Selecione os produtos e calcule a necessidade total de materiais considerando o estoque disponível.', () => import('./Necessidades.vue')],
  ['/ordens', 'Ordens de produção', 'Ordens de produção', 'Programe datas e prioridades, defina a sequência em cada linha e registre o que foi produzido.', () => import('./Ordens.vue')],
  ['/linhas', 'Linhas de produção', 'Linhas de produção', 'Onde cada ordem vai ser feita, quando, e quanto trabalho cada linha tem pela frente.', () => import('./Linhas.vue')],
]
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [...paginas.map(([path, menu, titulo, descricao, component]) => ({
    path, component, meta: { menu, titulo, descricao },
  })), { path: '/:outro(.*)*', redirect: '/' }],
  scrollBehavior: () => ({ top: 0 }),
})
const vuetify = createVuetify({
  components: { VAlert, VApp, VBtn, VCard, VDialog, VMain, VProgressLinear, VTable },
  theme: { themes: { light: { colors: { primary: '#ff7316', background: '#f6f7f9', surface: '#ffffff', 'on-primary': '#361500' } } } },
  defaults: { VBtn: { elevation: 0, rounded: 'lg', height: 38 }, VCard: { elevation: 0 }, VTable: { density: 'compact' } },
})
createApp(App).use(router).use(vuetify).mount('#app')
