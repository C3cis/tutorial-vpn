// Avisa antes de sair da página (outra rota ou fechar a aba) com alterações não salvas.
export function useAlteracoesPendentes(sujo: Ref<boolean>): {
  confirmarSaida: Ref<boolean>
  sair: () => Promise<void>
} {
  const confirmarSaida = ref(false)
  const destino = ref('')

  onBeforeRouteLeave((to) => {
    if (!sujo.value || destino.value === to.fullPath) return true

    destino.value = to.fullPath
    confirmarSaida.value = true

    return false
  })

  useEventListener('beforeunload', (evento: BeforeUnloadEvent) => {
    if (sujo.value) evento.preventDefault()
  })

  async function sair(): Promise<void> {
    await navigateTo(destino.value)
  }

  return { confirmarSaida, sair }
}
