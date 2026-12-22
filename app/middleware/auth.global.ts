// oxlint-disable-next-line consistent-return -- middleware sem retorno segue a navegação
export default defineNuxtRouteMiddleware(async (to, from) => {
  // * Trocar só a query (passo/sistema do tutorial) não muda a sessão
  if (import.meta.client && to.path === from.path) return

  const { user, refresh, isLoggedIn, ssoIndisponivel } = useUser()

  // * Atualizando a sessão
  await refresh()

  // * Login silencioso: só no SSR (navegação de documento), com a dica do SSO e sem tentativa recente
  if (import.meta.server && !isLoggedIn.value && !ssoIndisponivel.value) {
    const dica = useCookie('app_sso_hint')
    const tentou = useCookie('vpn_silent')

    if (dica.value && !tentou.value) {
      return navigateTo(loginUrl(to.fullPath, true), { external: true })
    }
  }

  // * O tutorial é público: só a administração exige login
  if (!to.path.startsWith('/adm')) return

  // * SSO fora do ar não é falta de sessão
  if (ssoIndisponivel.value) {
    return abortNavigation(createError({ status: 503, statusText: 'SSO indisponível' }))
  }

  if (!isLoggedIn.value) {
    return navigateTo(loginUrl(to.fullPath), { external: true })
  }

  // * Sem o grupo de administrador é o mesmo que não ter acesso
  if (user.value.level !== 'Administrador') {
    return abortNavigation(
      createError({ status: 403, statusText: 'Você não tem acesso à administração' }),
    )
  }
})
