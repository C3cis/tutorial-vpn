export function urlHttps(endereco: string): boolean {
  try {
    const u = new URL(endereco)

    return u.protocol === 'https:' && Boolean(u.hostname) && !u.username
  } catch {
    return false
  }
}
