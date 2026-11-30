import { ref } from 'vue'

export function usarRequisicao() {
  const ocupada = ref(false)
  const erro = ref('')
  let versao = 0
  async function executar(acao) {
    const atual = ++versao
    ocupada.value = true
    erro.value = ''
    try {
      const resultado = await acao()
      if (atual === versao) return resultado
    } catch (e) {
      if (atual === versao) erro.value = e.message || 'Falha ao consultar os dados.'
    } finally {
      if (atual === versao) ocupada.value = false
    }
  }
  return { ocupada, erro, executar }
}
