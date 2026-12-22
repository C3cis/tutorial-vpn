<script setup lang="ts">
  defineProps({
    value: { type: String, required: true },
  })
</script>

<template>
  <TabsContent :value="value" class="focus-visible:outline-none">
    <slot />
  </TabsContent>
</template>
