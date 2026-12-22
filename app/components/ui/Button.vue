<script setup lang="ts">
  const props = defineProps({
    variant: {
      type: String as PropType<'primary' | 'claro' | 'secondary' | 'ghost' | 'danger'>,
      default: 'primary',
    },
    size: { type: String as PropType<'md' | 'sm'>, default: 'md' },
    to: { type: String, default: '' },
    external: { type: Boolean, default: false },
    type: { type: String as PropType<'button' | 'submit'>, default: 'button' },
    disabled: { type: Boolean, default: false },
    block: { type: Boolean, default: false },
  })

  const variantes = {
    primary: 'border-transparent bg-primary text-white hover:bg-primary-hover hover:text-white',
    claro:
      'border-primary/20 bg-primary-100 text-primary-hover hover:bg-primary-200 hover:text-primary-hover',
    secondary: 'border-line-strong bg-surface text-ink hover:bg-soft-2 hover:text-ink',
    ghost: 'border-transparent bg-transparent text-ink-2 hover:bg-soft hover:text-ink',
    danger: 'border-danger-line bg-surface text-danger-fg hover:bg-[#fdf3f2] hover:text-danger-fg',
  } as const

  const tamanhos = {
    md: 'min-h-11 px-5 text-sm',
    sm: 'min-h-9 px-3.5 text-[13px]',
  } as const

  const classes = computed(() => [
    'inline-flex items-center justify-center gap-2 rounded-md border font-semibold no-underline transition-colors',
    'disabled:cursor-not-allowed disabled:opacity-45 aria-disabled:pointer-events-none aria-disabled:opacity-45',
    variantes[props.variant],
    tamanhos[props.size],
    props.block ? 'w-full' : '',
  ])
</script>

<template>
  <NuxtLink
    v-if="to"
    :to="to"
    :external="external"
    :target="external ? '_blank' : undefined"
    :rel="external ? 'noopener noreferrer' : undefined"
    :aria-disabled="disabled || undefined"
    :class="classes">
    <slot />
  </NuxtLink>
  <button v-else :type="type" :disabled="disabled" :class="classes">
    <slot />
  </button>
</template>
