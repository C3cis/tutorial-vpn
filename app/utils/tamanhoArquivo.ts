export function tamanhoArquivo(bytes: number): string {
  if (bytes < 1024) return `${bytes} bytes`

  return `${(bytes / 1024).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} KB`
}
