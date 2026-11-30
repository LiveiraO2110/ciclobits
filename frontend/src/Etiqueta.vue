<script setup>
import { cor, rotulo } from './formatos.js'
defineProps({ valor: String })
</script>
<template><span class="etiqueta" :class="cor(valor)"><slot>{{ rotulo(valor) }}</slot></span></template>
