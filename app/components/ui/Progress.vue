<script setup lang="ts">
  defineProps({
    value: { type: Number, default: 0 },
    label: { type: String, required: true },
  })
</script>

<template>
  <ProgressRoot
    :model-value="value"
    :aria-label="label"
    class="h-1.5 overflow-hidden rounded-full bg-track">
    <ProgressIndicator
      class="h-full rounded-full bg-primary transition-[width] duration-300"
      :style="{ width: `${value}%` }" />
  </ProgressRoot>
</template>
