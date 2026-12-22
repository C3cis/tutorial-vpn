<script setup lang="ts">
  defineProps({
    id: { type: String, required: true },
    label: { type: String, required: true },
    dica: { type: String, default: '' },
    erro: { type: String, default: '' },
    falta: { type: Boolean, default: false },
  })
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <div class="flex flex-wrap items-center gap-2">
      <UiLabel :for="id" class="text-sm">{{ label }}</UiLabel>
      <span
        v-if="falta"
        class="rounded-[4px] bg-warn-bg px-1.5 py-0.5 text-[11px] font-bold tracking-[0.04em] text-warn-fg uppercase">
        Falta link
      </span>
    </div>
    <slot />
    <p v-if="erro" :id="`${id}-erro`" class="m-0 text-xs font-medium text-danger-fg" role="alert">
      {{ erro }}
    </p>
    <p v-else-if="dica" :id="`${id}-dica`" class="m-0 text-xs text-ink-3">{{ dica }}</p>
  </div>
</template>
