<script setup lang="ts">
  const props = defineProps({
    sistemas: { type: Array as PropType<Sistema[]>, default: () => [] },
  })

  const itens = computed<UiOpcao[]>(() =>
    props.sistemas.map((s) => ({ value: s.chave, label: s.nome, icon: iconeSistema(s.chave) })),
  )
</script>

<template>
  <UiTabsList :items="itens" label="Sistemas" />
</template>
