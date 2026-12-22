<script setup lang="ts">
  import { getAssetsUrl } from '~/utils/servidores'

  const props = defineProps({
    usuarioId: { type: String, required: true },
    size: { type: String as PropType<'sm' | 'md'>, default: 'md' },
  })

  const tamanho = computed(() => (props.size === 'sm' ? 'size-8 text-[11px]' : 'size-9 text-xs'))

  const { production } = useRuntimeConfig().public
  const { assetsApiUrl } = getAssetsUrl(production)

  const foto = computed(() => `${assetsApiUrl}/photo/${props.usuarioId}`)
  const fotoErro = ref(false)

  watch(
    () => props.usuarioId,
    () => {
      fotoErro.value = false
    },
  )
</script>

<template>
  <img
    v-if="!fotoErro"
    :src="foto"
    alt=""
    width="36"
    height="36"
    :class="['shrink-0 rounded-full bg-navy-3 object-cover', tamanho]"
    @error="fotoErro = true" />
  <span
    v-else
    :class="[
      'grid shrink-0 place-items-center rounded-full bg-primary font-bold tracking-[0.04em] text-white',
      tamanho,
    ]"
    aria-hidden="true">
    {{ iniciais(usuarioId) }}
  </span>
</template>
