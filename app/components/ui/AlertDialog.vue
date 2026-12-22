<script setup lang="ts">
  defineProps({
    titulo: { type: String, required: true },
    descricao: { type: String, default: '' },
    confirmar: { type: String, default: 'Confirmar' },
    cancelar: { type: String, default: 'Cancelar' },
    perigo: { type: Boolean, default: false },
  })

  const aberto = defineModel<boolean>({ default: false })

  const emit = defineEmits<(event: 'confirmar') => void>()
</script>

<template>
  <AlertDialogRoot v-model:open="aberto">
    <AlertDialogTrigger v-if="$slots.default" as-child>
      <slot />
    </AlertDialogTrigger>
    <AlertDialogPortal>
      <AlertDialogOverlay class="fixed inset-0 z-40 bg-navy/50" />
      <AlertDialogContent
        class="fixed top-1/2 left-1/2 z-50 flex w-[calc(100%-32px)] max-w-md -translate-1/2 flex-col gap-3 rounded-lg bg-surface p-6 shadow-xl">
        <AlertDialogTitle class="text-lg font-bold text-ink">{{ titulo }}</AlertDialogTitle>
        <AlertDialogDescription v-if="descricao" class="text-sm leading-relaxed text-ink-2">
          {{ descricao }}
        </AlertDialogDescription>
        <div class="mt-2 flex flex-wrap justify-end gap-2">
          <AlertDialogCancel as-child>
            <UiButton variant="secondary">{{ cancelar }}</UiButton>
          </AlertDialogCancel>
          <AlertDialogAction as-child>
            <UiButton :variant="perigo ? 'danger' : 'primary'" @click="emit('confirmar')">
              {{ confirmar }}
            </UiButton>
          </AlertDialogAction>
        </div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialogRoot>
</template>
