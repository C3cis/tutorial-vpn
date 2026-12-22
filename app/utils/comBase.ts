// Arquivos do public/ e da API (/go/...) ficam sob o app.baseURL; o template não o prefixa sozinho.
export function comBase(caminho: string): string {
  if (!caminho.startsWith('/')) return caminho

  return `${useRuntimeConfig().app.baseURL.replace(/\/$/u, '')}${caminho}`
}
