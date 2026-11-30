const base = (import.meta.env.VITE_API_URL || '/api/v1').replace(/\/$/, '')

export async function api(caminho, method = 'GET', dados) {
  const resposta = await fetch(base + caminho, {
    method,
    headers: { Accept: 'application/json', ...(dados === undefined ? {} : { 'Content-Type': 'application/json' }) },
    body: dados === undefined ? undefined : JSON.stringify(dados),
  })
  const json = resposta.headers.get('content-type')?.includes('application/json')
    ? await resposta.json() : null
  if (!resposta.ok || json?.sucesso === false || (json === null && resposta.status !== 204)) {
    const mensagem = json?.mensagem || json?.erro?.mensagem || (typeof json?.erro === 'string' ? json.erro : '')
    throw new Error(mensagem || 'A API não respondeu a ' + caminho + ' (HTTP ' + resposta.status + ').')
  }
  return Array.isArray(json?.valores) ? json.valores : json
}

export const chave = encodeURIComponent
