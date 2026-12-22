<script setup lang="ts">
  const fechado = useLocalStorage('vpn:aviso-solicitacao-fechado', false)
</script>

<template>
  <div
    v-if="!fechado"
    role="alert"
    class="flex items-start gap-3 rounded-lg border border-danger-line bg-[#fdf3f2] px-4 py-3 text-danger-fg sm:px-[22px]">
    <Icon name="lucide:circle-alert" class="mt-0.5 size-5 shrink-0" aria-hidden="true" />
    <p class="m-0 flex-1 text-[13px] leading-relaxed">
      <span class="font-semibold">Solicitação de acesso:</span>
      envie um e-mail para
      <NuxtLink
        to="mailto:suporte@example.com"
        external
        class="font-semibold text-danger-fg underline hover:text-danger-fg">
        suporte@example.com</NuxtLink
      >
      e peça a liberação.
    </p>
    <button
      type="button"
      class="grid size-7 shrink-0 cursor-pointer place-content-center rounded-md text-danger-fg transition-colors hover:bg-danger-line/60 focus-visible:outline-2 focus-visible:outline-danger-fg"
      aria-label="Fechar aviso"
      @click="fechado = true">
      <Icon name="lucide:x" class="size-4" aria-hidden="true" />
    </button>
  </div>
</template>
