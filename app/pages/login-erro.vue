<script setup lang="ts">
  useSeoMeta({ title: 'Não foi possível entrar' })

  const { login } = useUser()
</script>

<template>
  <main class="flex min-h-screen items-center justify-center p-4">
    <UiCard padding="lg" class="flex w-full max-w-md flex-col items-start gap-4">
      <Icon name="lucide:log-in" class="size-7 text-primary" aria-hidden="true" />
      <h1 class="m-0 text-xl font-bold">Não foi possível entrar agora</h1>
      <p class="m-0 text-[15px] leading-relaxed text-ink-2">
        O login no SSO do CBPF não terminou. Tente de novo; se continuar, procure o suporte de TI.
      </p>
      <div class="flex flex-wrap gap-2">
        <UiButton @click="login">Tentar de novo</UiButton>
        <UiButton variant="secondary" to="/">Voltar ao tutorial</UiButton>
      </div>
    </UiCard>
  </main>
</template>
