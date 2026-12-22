export function useOvpn(): ReturnType<typeof useApi<ArquivoOvpn | null>> {
  return useApi<ArquivoOvpn | null>('/ovpn', { key: 'ovpn', default: () => null })
}
