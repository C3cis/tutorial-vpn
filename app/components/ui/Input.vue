<script setup lang="ts">
  defineProps({
    id: { type: String, required: true },
    type: { type: String, default: 'text' },
    placeholder: { type: String, default: '' },
    mono: { type: Boolean, default: false },
    invalid: { type: Boolean, default: false },
    describedby: { type: String, default: '' },
  })

  const model = defineModel<string>({ default: '' })
</script>

<template>
  <input
    :id="id"
    v-model="model"
    :type="type"
    :placeholder="placeholder"
    :aria-invalid="invalid || undefined"
    :aria-describedby="describedby || undefined"
    :class="[
      'min-h-11 w-full rounded-md border bg-surface px-3 text-sm text-ink placeholder:text-ink-3',
      'aria-invalid:border-danger-fg',
      mono ? 'font-mono' : '',
      invalid ? 'border-danger-fg' : 'border-line-strong',
    ]" />
</template>
