<script setup lang="ts">
  useSeoMeta({
    title: 'Problemas comuns',
    description: 'Soluções para os problemas mais comuns ao instalar e conectar a VPN do CBPF.',
  })

  defineOgImage(
    'Basic.takumi',
    {
      title: 'Problemas comuns',
      description: 'Soluções para os problemas mais comuns ao instalar e conectar a VPN do CBPF.',
    },
    { height: 630 },
  )

  const { tutorial, erro } = await useTutorial()
</script>

<template>
  <div class="flex min-h-screen flex-col">
    <NuxtLink
      to="#conteudo"
      class="sr-only z-50 rounded-md bg-surface px-4 py-3 font-semibold focus:not-sr-only focus:fixed focus:top-2 focus:left-2">
      Pular para o conteúdo
    </NuxtLink>

    <AppHeader />

    <main
      id="conteudo"
      class="mx-auto flex w-full largura-site flex-1 flex-col items-start gap-4 px-4 pt-7 pb-14 sm:px-6">
      <UiButton variant="ghost" size="sm" to="/">
        <Icon name="lucide:arrow-left" class="size-4" aria-hidden="true" />
        Voltar ao tutorial
      </UiButton>

      <TutorialCommonProblems
        v-if="tutorial"
        :problemas="tutorial.problemasComuns"
        :salvar-senha="tutorial.salvarSenha"
        nivel="h1"
        class="w-full" />

      <UiCard v-else-if="erro" padding="lg" class="flex max-w-md flex-col gap-3">
        <h1 class="m-0 text-xl font-bold">Não foi possível carregar os problemas comuns</h1>
        <p class="m-0 text-[15px] leading-relaxed text-ink-2">
          Tente de novo em alguns minutos. Se continuar, procure o suporte de TI do CBPF.
        </p>
      </UiCard>
    </main>

    <AppFooter />
    <AppScrollButton />
  </div>
</template>
