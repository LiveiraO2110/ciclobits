const numeros = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 3 })
export const numero = valor => valor == null ? '—' : numeros.format(valor)
export const data = valor => valor ? valor.slice(0, 10).split('-').reverse().join('/') : '—'
export const dia = valor => Date.parse(valor) / 86400000
export const dataISO = valor => new Date(valor * 86400000).toISOString().slice(0, 10)
export const rotulo = valor => ({
  aceito: 'Aceito', pendente: 'Pendente', em_producao: 'Em andamento', atendido: 'Entregue', cancelado: 'Cancelado',
  planejada: 'Planejada', liberada: 'Planejada', concluida: 'Concluída', cancelada: 'Cancelada',
  atrasada: 'Atrasada', suficiente: 'Suficiente', abaixo_do_minimo: 'Abaixo do mínimo',
  falta: 'Falta', falta_material: 'Falta material', atendivel: 'Atendível',
  alta: 'Alta', normal: 'Média', baixa: 'Baixa',
})[valor] || valor || '—'
export const cor = valor => ({
  atendivel: 'verde', suficiente: 'verde', concluida: 'verde', atendido: 'verde',
  falta: 'vermelho', falta_material: 'vermelho', atrasada: 'vermelho', alta: 'vermelho',
  abaixo_do_minimo: 'amarelo', normal: 'amarelo', em_producao: 'azul',
})[valor] || 'cinza'
export const situacaoOrdem = ordem => ordem.atrasada ? 'atrasada' : ordem.status
export const ordemAberta = ordem => !['concluida', 'cancelada'].includes(ordem.status)
export const podeGerarOrdem = pedido => pedido.materiais === 'atendivel'
  && pedido.status === 'aceito'
  && pedido.quantidade_a_produzir > 0
  && !pedido.ordens?.some(ordemAberta)
export const unidade = valor => valor === 'L' ? valor : valor?.toLowerCase()
export const soma = (lista, campo) => lista.reduce((total, item) => total + (item[campo] || 0), 0)
