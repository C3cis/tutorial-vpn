<script setup lang="ts">
  const { aberto, titulo, mensagem, tipo } = useToast
</script>

<template>
  <ToastRoot
    v-model:open="aberto"
    :duration="4000"
    :class="[
      'flex items-start gap-3 rounded-md border bg-surface p-4 shadow-lg',
      tipo === 'error' ? 'border-danger-line' : 'border-line',
    ]">
    <Icon
      :name="tipo === 'error' ? 'lucide:triangle-alert' : 'lucide:circle-check'"
      :class="['mt-0.5 size-5 shrink-0', tipo === 'error' ? 'text-danger-fg' : 'text-ok']"
      aria-hidden="true" />
    <div class="flex min-w-0 flex-1 flex-col gap-0.5">
      <ToastTitle class="text-sm font-semibold text-ink">{{ titulo }}</ToastTitle>
      <ToastDescription v-if="mensagem" class="text-[13px] text-ink-2">
        {{ mensagem }}
      </ToastDescription>
    </div>
    <ToastClose
      aria-label="Fechar aviso"
      class="-m-2 flex size-11 shrink-0 cursor-pointer items-center justify-center rounded-sm text-ink-3 hover:text-ink">
      <Icon name="lucide:x" class="size-4" aria-hidden="true" />
    </ToastClose>
  </ToastRoot>
</template>
