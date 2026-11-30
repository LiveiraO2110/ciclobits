<script setup>
import { useRoute } from 'vue-router'
defineProps({ descricao: String })
const rota = useRoute()
</script>
<template>
  <div class="titulo-pagina">
    <div><h1>{{ rota.meta.titulo }}</h1><p v-if="descricao || rota.meta.descricao">{{ descricao || rota.meta.descricao }}</p></div>
    <slot />
  </div>
</template>
