<script setup lang="ts">
  defineProps({
    text: { type: String, required: true },
  })
</script>

<template>
  <TooltipRoot>
    <TooltipTrigger as-child>
      <slot />
    </TooltipTrigger>
    <TooltipPortal>
      <TooltipContent
        :side-offset="6"
        class="z-50 rounded-sm bg-navy px-2.5 py-1.5 text-xs font-medium text-white shadow-lg">
        {{ text }}
        <TooltipArrow class="fill-navy" />
      </TooltipContent>
    </TooltipPortal>
  </TooltipRoot>
</template>
