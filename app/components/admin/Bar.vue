<script setup lang="ts">
  import type { RouteLocationRaw } from 'vue-router'

  const route = useRoute()
  const aberto = useTutorialAberto()

  function query(nome: string): string {
    const valor = route.query[nome]

    return typeof valor === 'string' ? valor : ''
  }

  function semVazios(q: Record<string, string>): Record<string, string> {
    return Object.fromEntries(Object.entries(q).filter(([, v]) => v))
  }

  // Na página pública, leva o sistema, a distribuição e o passo que estão abertos; dentro do
  // admin, mantém o sistema e a distribuição ao trocar de aba.
  const contexto = computed<TutorialAberto>(() =>
    route.path === '/'
      ? aberto.value
      : { sistema: query('sistema'), variante: query('variante'), passo: '' },
  )

  const abas = computed<{ path: string; to: RouteLocationRaw; label: string; icon: string }[]>(
    () => [
      {
        path: '/adm/links',
        to: { path: '/adm/links', query: semVazios({ sistema: contexto.value.sistema }) },
        label: 'Links e vídeos',
        icon: 'lucide:link',
      },
      {
        path: '/adm/tutorial',
        to: { path: '/adm/tutorial', query: semVazios({ ...contexto.value }) },
        label: 'Editar tutorial',
        icon: 'lucide:pencil',
      },
      {
        path: '/adm/historico',
        to: '/adm/historico',
        label: 'Histórico',
        icon: 'lucide:history',
      },
    ],
  )
</script>

<template>
  <div class="border-y border-admin-bar-line bg-admin-bar text-ink">
    <div
      class="mx-auto flex largura-site flex-wrap items-center gap-x-6 gap-y-1 px-4 sm:flex-nowrap sm:px-6">
      <span
        class="flex shrink-0 items-center gap-1.5 pt-2.5 text-[11px] font-bold tracking-[0.14em] text-admin-bar-fg uppercase sm:pt-0">
        <Icon name="lucide:shield-check" class="size-4" aria-hidden="true" />
        Administração
      </span>
      <nav
        aria-label="Administração"
        class="-mx-4 flex [scrollbar-width:none] gap-1 overflow-x-auto px-4 sm:mx-0 sm:px-0">
        <NuxtLink
          v-for="aba in abas"
          :key="aba.path"
          :to="aba.to"
          :aria-current="route.path === aba.path ? 'page' : undefined"
          class="flex min-h-11 shrink-0 items-center gap-2 border-b-2 px-3 text-sm font-semibold whitespace-nowrap no-underline transition-colors"
          :class="
            route.path === aba.path
              ? 'border-admin-badge text-ink hover:text-ink'
              : 'border-transparent text-ink-2 hover:text-ink'
          ">
          <Icon :name="aba.icon" class="size-4" aria-hidden="true" />
          {{ aba.label }}
        </NuxtLink>
      </nav>
    </div>
  </div>
</template>
