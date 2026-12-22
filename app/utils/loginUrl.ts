// O navigateTo com external não prefixa o app.baseURL, e o Go devolve o caminho já com o /vpn.
export function loginUrl(caminho: string, silencioso = false): string {
  const { baseURL } = useRuntimeConfig().app
  const silent = silencioso ? 'silent=1&' : ''

  return `${baseURL}go/auth/login?${silent}return=${encodeURIComponent(caminho)}`
}
