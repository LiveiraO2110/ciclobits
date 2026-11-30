<script setup>
defineProps({ opcoes: Array })
const valor = defineModel()
</script>
<template>
  <div class="filtros">
    <v-btn v-for="opcao in opcoes" :key="opcao.valor" height="30" size="small" :class="{ selecionado: valor === opcao.valor }" :aria-pressed="valor === opcao.valor" @click="valor = opcao.valor">{{ opcao.texto }}</v-btn>
  </div>
</template>
