<script setup lang="ts">
  const model = defineModel<string>({ required: true })
</script>

<template>
  <TabsRoot v-model="model" activation-mode="manual">
    <slot />
  </TabsRoot>
</template>
