<script setup lang="ts">
  defineProps({
    as: { type: String, default: 'div' },
    padding: { type: String as PropType<'sm' | 'md' | 'lg'>, default: 'md' },
  })

  const paddings = { sm: 'p-4', md: 'px-[22px] py-[18px]', lg: 'p-5 sm:p-[26px]' } as const
</script>

<template>
  <component :is="as" :class="['rounded-lg border border-line bg-surface', paddings[padding]]">
    <slot />
  </component>
</template>
