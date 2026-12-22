<script setup lang="ts">
  const props = defineProps({
    texto: { type: String, default: '' },
    as: { type: String, default: 'p' },
  })

  const trechos = computed(() => trechosNegrito(props.texto))
</script>

<template>
  <component :is="as" class="whitespace-pre-line">
    <template v-for="(trecho, i) in trechos" :key="i">
      <a
        v-if="trecho.email"
        :href="`mailto:${trecho.texto}`"
        :class="['underline underline-offset-2', trecho.negrito ? 'font-semibold' : '']">
        {{ trecho.texto }}
      </a>
      <strong v-else-if="trecho.negrito" class="font-semibold text-ink">{{ trecho.texto }}</strong>
      <template v-else>{{ trecho.texto }}</template>
    </template>
  </component>
</template>
