<script setup>
defineProps({ titulo: String, descricao: String, largura: { type: Number, default: 680 }, erro: String, ocupada: Boolean, confirmar: String })
const aberta = defineModel({ type: Boolean })
defineEmits(['confirmar'])
</script>
<template>
  <v-dialog v-model="aberta" :max-width="largura" :persistent="ocupada" aria-labelledby="titulo-janela">
    <v-card class="janela">
      <form @submit.prevent="$emit('confirmar')">
        <div class="entre"><h2 id="titulo-janela">{{ titulo }}</h2><button type="button" class="fechar" aria-label="Fechar" :disabled="ocupada" @click="aberta = false">×</button></div>
        <p v-if="descricao" class="janela-descricao">{{ descricao }}</p>
        <v-alert v-if="erro" type="error" variant="tonal" density="compact" class="erro">{{ erro }}</v-alert>
        <slot />
        <div class="rodape-janela">
          <v-btn variant="outlined" :disabled="ocupada" @click="aberta = false">{{ confirmar ? 'Cancelar' : 'Fechar' }}</v-btn>
          <v-btn v-if="confirmar" type="submit" color="primary" :loading="ocupada">{{ confirmar }}</v-btn>
        </div>
      </form>
    </v-card>
  </v-dialog>
</template>
