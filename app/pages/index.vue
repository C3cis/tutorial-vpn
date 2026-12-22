<script setup lang="ts">
  useSeoMeta({
    title: 'Instalação e conexão',
    description: 'Passo a passo para instalar e conectar a VPN do CBPF em cada sistema.',
  })

  defineOgImage(
    'Basic.takumi',
    { description: 'Passo a passo para instalar e conectar a VPN do CBPF em cada sistema.' },
    { height: 630 },
  )

  const { tutorial, erro } = await useTutorial()

  const {
    sistemas,
    sistema,
    variantesPrincipais,
    variante,
    varianteTerminal,
    passos,
    indice,
    passo,
    etapas,
    progresso,
    escolherSistema,
    escolherVariante,
    irPara,
  } = useNavegacaoTutorial(tutorial)

  const card = useTemplateRef<{ focar: () => void }>('card')
  const aberto = useTutorialAberto()

  watchEffect(() => {
    aberto.value = {
      sistema: sistema.value?.chave ?? '',
      variante: variante.value?.chave ?? '',
      passo: passo.value?.id ?? '',
    }
  })

  const so = computed({
    get: () => sistema.value?.chave ?? '',
    set: (id: string) => void escolherSistema(id),
  })

  const distro = computed({
    get: () => variante.value?.chave ?? '',
    set: (id: string) => void escolherVariante(id),
  })

  async function mover(i: number): Promise<void> {
    await irPara(i)
    card.value?.focar()
  }
</script>

<template>
  <div class="flex min-h-screen flex-col">
    <NuxtLink
      to="#conteudo"
      class="sr-only z-50 rounded-md bg-surface px-4 py-3 font-semibold focus:not-sr-only focus:fixed focus:top-2 focus:left-2">
      Pular para o conteúdo
    </NuxtLink>

    <UiTabs v-if="tutorial && sistema" v-model="so" class="flex-1">
      <AppHeader>
        <TutorialOsTabs :sistemas="sistemas" />
      </AppHeader>

      <UiTabsPanel :value="sistema.chave">
        <main
          id="conteudo"
          class="mx-auto flex largura-site flex-col gap-7 px-4 pt-7 pb-14 sm:px-6">
          <div class="flex flex-col gap-3">
            <ClientOnly>
              <TutorialAvisoSolicitacao />
            </ClientOnly>
            <TutorialOvpnDownload />
          </div>

          <div class="flex flex-wrap items-start gap-7">
            <div class="flex min-w-0 flex-[999_1_560px] flex-col gap-4">
              <TutorialSystemHeader
                v-model:variante="distro"
                :sistema="sistema"
                :variantes="variantesPrincipais"
                :etapas="etapas"
                :progresso="progresso"
                :aviso="variante?.aviso"
                @ir="mover" />

              <TutorialStepCard
                v-if="passo"
                ref="card"
                :passo="passo"
                :numero="indice + 1"
                :total="passos.length">
                <template #rodape>
                  <TutorialStepNav
                    :inicio="indice === 0"
                    :fim="indice === passos.length - 1"
                    @voltar="mover(indice - 1)"
                    @avancar="mover(indice + 1)" />
                </template>
              </TutorialStepCard>
            </div>

            <aside
              class="flex w-full flex-[1_1_300px] flex-col gap-4 lg:max-w-[360px] 2xl:max-w-[420px]">
              <TutorialVideoCard :video="sistema.video" :nome="sistema.nome" />
              <TutorialStepList :passos="passos" :atual="indice" @ir="mover" />
            </aside>
          </div>

          <TutorialTerminalOptional
            v-if="varianteTerminal?.passos.length"
            :variante="varianteTerminal" />
        </main>
      </UiTabsPanel>
    </UiTabs>

    <main v-else-if="erro" id="conteudo" class="flex flex-1 items-center justify-center p-4">
      <UiCard padding="lg" class="flex max-w-md flex-col gap-3">
        <h1 class="m-0 text-xl font-bold">Não foi possível carregar o tutorial</h1>
        <p class="m-0 text-[15px] leading-relaxed text-ink-2">
          Tente de novo em alguns minutos. Se continuar, procure o suporte de TI do CBPF.
        </p>
      </UiCard>
    </main>

    <AppFooter />
    <AppScrollButton />
  </div>
</template>
