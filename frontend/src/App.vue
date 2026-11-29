<script setup>
import { useRouter } from 'vue-router'
const rotas = useRouter().options.routes.filter(rota => rota.meta)
const logo = import.meta.env.BASE_URL + 'ciclobits.png'
</script>

<template>
  <v-app>
    <header class="cabecalho" :class="{ 'cabecalho-visao': $route.path === '/', 'cabecalho-necessidades': $route.path === '/necessidades' }">
      <router-link to="/" class="marca"><img :src="logo" alt="CicloBits PCP" width="56" height="58"></router-link>
      <nav aria-label="Navegação principal">
        <router-link v-for="rota in rotas" :key="rota.path" :to="rota.path">{{ rota.meta.menu }}</router-link>
      </nav>
    </header>
    <v-main class="conteudo"><router-view /></v-main>
  </v-app>
</template>
