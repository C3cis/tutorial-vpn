<template>
  <div class="flex min-h-screen flex-col">
    <NuxtLink
      to="#conteudo"
      class="sr-only z-50 rounded-md bg-surface px-4 py-3 font-semibold focus:not-sr-only focus:fixed focus:top-2 focus:left-2">
      Pular para o conteúdo
    </NuxtLink>
    <AppHeader>
      <AdminTutorialLinks />
    </AppHeader>
    <main id="conteudo" class="mx-auto w-full largura-site flex-1 px-4 pt-7 pb-14 sm:px-6">
      <slot />
    </main>
    <AppFooter />
    <AppScrollButton />
  </div>
</template>
