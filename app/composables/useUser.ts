async function login(): Promise<void> {
  const { pathname, search, hash } = globalThis.location
  const base = useRuntimeConfig().app.baseURL.replace(/\/$/u, '')

  await navigateTo(loginUrl(pathname.slice(base.length) + search + hash), { external: true })
}

async function logout(): Promise<void> {
  const { url } = await useNuxtApp().$api<{ url: string }>('/auth/logout', { method: 'post' })

  await navigateTo(url, { external: true })
}

export function useUser(): {
  user: ComputedRef<{ usuarioId: string; level: Level }>
  isLoggedIn: ComputedRef<boolean>
  ssoIndisponivel: ComputedRef<boolean>
  refresh: () => Promise<void>
  login: () => Promise<void>
  logout: () => Promise<void>
} {
  const { proxy } = useScriptUmamiAnalytics()

  const {
    data,
    error,
    refresh: refreshU,
  } = useApi<SessionRes>('/session', {
    immediate: false,
  })

  const user = computed(() => ({
    usuarioId: data.value?.usuarioId ?? '',
    level: data.value?.level ?? 'Comum',
  }))

  const isLoggedIn = computed(() => Boolean(user.value.usuarioId))
  const ssoIndisponivel = computed(() => error.value?.status === 503)

  async function refresh(): Promise<void> {
    await refreshU()

    if (import.meta.client && user.value.usuarioId) proxy.identify(user.value.usuarioId)
  }

  return { user, isLoggedIn, ssoIndisponivel, refresh, login, logout }
}
