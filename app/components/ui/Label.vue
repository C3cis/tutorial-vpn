<script setup lang="ts">
  import { Label as RekaLabel } from 'reka-ui'

  defineProps({
    for: { type: String, required: true },
  })
</script>

<template>
  <RekaLabel :for="$props.for" class="text-[13px] font-semibold text-ink">
    <slot />
  </RekaLabel>
</template>
