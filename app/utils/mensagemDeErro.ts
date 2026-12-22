export function mensagemDeErro(error: unknown, padrao: string): string {
  if (typeof error !== 'object' || error === null || !('data' in error)) return padrao

  const { data } = error

  if (typeof data === 'object' && data !== null && 'message' in data) {
    return typeof data.message === 'string' && data.message ? data.message : padrao
  }

  return padrao
}
