const icones: Record<string, string> = {
  windows: 'lucide:monitor',
  macos: 'lucide:laptop',
  linux: 'lucide:square-terminal',
  android: 'lucide:smartphone',
  ios: 'lucide:tablet-smartphone',
}

const marcas: Record<string, UiMarca[]> = {
  debian: [
    { icon: 'simple-icons:debian', cor: 'text-[#a81d33]' },
    { icon: 'simple-icons:ubuntu', cor: 'text-[#e95420]' },
  ],
  rhel: [{ icon: 'simple-icons:redhat', cor: 'text-[#ee0000]' }],
}

export function iconeSistema(chave: string): string {
  return icones[chave] ?? 'lucide:monitor-smartphone'
}

export function marcasVariante(chave: string): UiMarca[] {
  return marcas[chave] ?? []
}
