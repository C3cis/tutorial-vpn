<script setup lang="ts">
  defineProps({
    inicio: { type: Boolean, default: false },
    fim: { type: Boolean, default: false },
  })

  const emit = defineEmits<(event: 'voltar' | 'avancar') => void>()
</script>

<template>
  <nav aria-label="Navegação entre passos" class="flex flex-wrap justify-between gap-3">
    <UiButton variant="secondary" :disabled="inicio" @click="emit('voltar')">← Voltar</UiButton>
    <UiButton :disabled="fim" class="px-[22px]" @click="emit('avancar')">
      {{ fim ? 'Concluído' : 'Próximo passo →' }}
    </UiButton>
  </nav>
</template>
