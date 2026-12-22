<script setup lang="ts">
  import { getAssetsUrl } from '~/utils/servidores'

  const { production } = useRuntimeConfig().public
  const { user } = useUser()
  const { assetsApiUrl } = getAssetsUrl(production)
  const { proxy } = useScriptUmamiAnalytics()

  const { data } = await useFetch<AppsRes>(`${assetsApiUrl}/apps`, {
    method: 'POST',
    body: { usuarioId: user.value.usuarioId, origem: 'vpn' },
    lazy: true,
  })

  const coordenacoes = ['cotec', 'coedu', 'coins', 'coadm', 'cosmo', 'coteo', 'cohep', 'coman']

  const grupos = computed(() =>
    [
      { nome: 'Sistemas do CBPF', itens: data.value?.apps ?? [] },
      { nome: 'Eventos', itens: data.value?.eventos ?? [] },
      { nome: 'Laboratórios', itens: data.value?.laboratorios ?? [] },
      { nome: 'Pesquisadores', itens: data.value?.pesquisadores ?? [] },
      ...coordenacoes.map((sigla) => ({
        nome: sigla.toUpperCase(),
        itens: data.value?.coordenacoes[sigla] ?? [],
      })),
    ].filter((grupo) => grupo.itens.length > 0),
  )

  function abrir(app: AppPage): void {
    proxy.track('abrir projeto', { projeto: app.name })
  }
</script>

<template>
  <PopoverRoot>
    <PopoverTrigger
      aria-label="Atalhos do CBPF"
      class="grid size-11 shrink-0 cursor-pointer place-content-center rounded-md border border-navy-3 bg-transparent text-on-navy transition-colors hover:bg-navy-2 hover:text-white focus-visible:outline-white data-[state=open]:bg-page data-[state=open]:text-navy sm:size-9">
      <Icon name="lucide:layout-grid" class="size-4" aria-hidden="true" />
    </PopoverTrigger>

    <PopoverPortal>
      <PopoverContent
        :side-offset="8"
        align="end"
        class="z-50 w-104 max-w-[calc(100vw-2rem)] overflow-hidden rounded-lg border border-line bg-surface text-ink shadow-xl">
        <div class="border-b border-line px-5 py-4">
          <p class="m-0 text-[11px] font-bold tracking-[0.12em] text-primary uppercase">CBPF</p>
          <p class="m-0 mt-1 text-xl font-semibold">Atalhos do CBPF</p>
          <p class="m-0 mt-0.5 text-[13px] text-ink-3">Acesse as páginas e os serviços do CBPF</p>
        </div>

        <div class="flex max-h-112 flex-col gap-5 overflow-y-auto p-3">
          <section v-for="grupo in grupos" :key="grupo.nome" :aria-label="grupo.nome">
            <p class="m-0 px-2 text-[11px] font-bold tracking-[0.06em] text-ink-3 uppercase">
              {{ grupo.nome }}
            </p>

            <div class="mt-2 grid grid-cols-4 gap-1">
              <NuxtLink
                v-for="app in grupo.itens"
                :key="app.url"
                :to="app.url"
                :title="app.description"
                external
                target="_blank"
                class="group flex flex-col items-center gap-2 rounded-md px-1 pt-3 pb-2 text-ink no-underline transition-colors hover:bg-soft-2 hover:text-ink"
                @click="() => abrir(app)">
                <img
                  :src="`${assetsApiUrl}/logos/${app.icon}`"
                  alt=""
                  width="48"
                  height="48"
                  loading="lazy"
                  decoding="async"
                  class="size-12 rounded-md shadow-sm ring-1 ring-line transition-transform group-hover:-translate-y-0.5" />
                <span class="line-clamp-2 w-full text-center text-xs leading-tight">
                  {{ app.name }}
                </span>
              </NuxtLink>
            </div>
          </section>

          <p v-if="!grupos.length" class="m-0 px-2 text-[13px] text-ink-3">
            Não foi possível carregar os atalhos agora.
          </p>
        </div>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
