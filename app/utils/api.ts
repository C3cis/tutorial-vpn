export function mensagemDaApi(error: unknown): string | undefined {
  if (typeof error !== 'object' || !error || !('data' in error)) return undefined

  const { data } = error

  if (typeof data !== 'object' || !data || !('message' in data)) return undefined

  return typeof data.message === 'string' ? data.message : undefined
}
