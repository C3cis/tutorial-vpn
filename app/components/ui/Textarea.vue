<script setup lang="ts">
  defineProps({
    id: { type: String, required: true },
    rows: { type: Number, default: 4 },
    placeholder: { type: String, default: '' },
  })

  const model = defineModel<string>({ default: '' })
</script>

<template>
  <textarea
    :id="id"
    v-model="model"
    :rows="rows"
    :placeholder="placeholder"
    class="w-full rounded-md border border-line-strong bg-surface px-3 py-2.5 text-sm leading-relaxed text-ink placeholder:text-ink-3" />
</template>
