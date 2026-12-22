<script setup lang="ts">
  const { y } = useWindowScroll()
  const { height: janela } = useWindowSize()
  const altura = ref(0)

  // Aparece só em página maior que a tela: no meio dela leva uma tela para baixo; perto do fim,
  // volta ao topo.
  const longa = computed(() => altura.value > janela.value * 1.3)
  const noFim = computed(() => y.value + janela.value >= altura.value - 80)

  function medir(): void {
    altura.value = document.documentElement.scrollHeight
  }

  const corpo = ref<HTMLElement | null>(null)

  useResizeObserver(corpo, medir)
  onMounted(() => {
    corpo.value = document.body
    medir()
  })

  function rolar(): void {
    globalThis.scrollTo({
      top: noFim.value ? 0 : y.value + janela.value * 0.8,
      behavior: 'smooth',
    })
  }
</script>

<template>
  <!-- A faixa tem a largura do conteúdo: o botão acompanha a borda direita da página, e não a da janela. -->
  <div v-if="longa" class="pointer-events-none fixed inset-x-0 bottom-4 z-30 sm:bottom-6">
    <div class="mx-auto flex largura-site justify-end px-4 sm:px-6">
      <button
        type="button"
        :aria-label="noFim ? 'Voltar ao topo da página' : 'Rolar a página para baixo'"
        class="pointer-events-auto grid size-11 cursor-pointer place-content-center rounded-full border border-line bg-surface text-ink-2 shadow-lg transition-colors hover:bg-soft hover:text-ink"
        @click="rolar">
        <Icon
          name="lucide:arrow-down"
          :class="['size-5 transition-transform', noFim ? 'rotate-180' : '']"
          aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
