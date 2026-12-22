export function iniciais(nome: string): string {
  const partes = nome
    .trim()
    .split(/[\s._-]+/u)
    .filter(Boolean)

  if (partes.length > 1) return `${partes[0]?.[0] ?? ''}${partes.at(-1)?.[0] ?? ''}`.toUpperCase()

  return nome.trim().slice(0, 2).toUpperCase()
}
