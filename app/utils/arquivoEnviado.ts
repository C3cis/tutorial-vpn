export function arquivoEnviado(endereco: string): boolean {
  return endereco.startsWith('/go/arquivo/')
}
