<script setup lang="ts">
  useHead({ htmlAttrs: { lang: 'pt-BR' } })
</script>

<template>
  <UiProviders>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
    <AppAvisoAtualizacao />
  </UiProviders>
</template>
