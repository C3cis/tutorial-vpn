<script setup lang="ts">
  defineProps({
    icone: { type: String, required: true },
    titulo: { type: String, required: true },
  })
</script>

<template>
  <div class="flex items-center gap-2.5">
    <span
      class="flex size-8 items-center justify-center rounded-md bg-primary-50 text-primary-hover"
      aria-hidden="true">
      <Icon :name="icone" class="size-4" />
    </span>
    <h2 class="m-0 text-[17px] font-bold">{{ titulo }}</h2>
  </div>
</template>
