<script setup lang="ts">
  defineProps({
    passo: { type: Object as PropType<Passo>, required: true },
    numero: { type: Number, required: true },
    total: { type: Number, required: true },
  })

  const titulo = useTemplateRef<HTMLHeadingElement>('titulo')

  function focar(): void {
    titulo.value?.focus()
  }

  defineExpose({ focar })
</script>

<template>
  <UiCard as="section" padding="lg" class="flex flex-col gap-[18px]">
    <div class="flex flex-col items-start gap-3 sm:flex-row sm:gap-4">
      <span
        class="hidden size-10 flex-none items-center justify-center rounded-[10px] bg-primary-50 font-bold text-primary-hover sm:flex"
        aria-hidden="true">
        {{ numero }}
      </span>
      <div class="flex min-w-0 flex-col gap-1.5">
        <span class="text-xs font-bold tracking-[0.06em] text-primary uppercase">
          {{ passo.etapa }} · Passo {{ numero }} de {{ total }}
        </span>
        <h2
          ref="titulo"
          tabindex="-1"
          class="m-0 text-xl leading-tight font-bold focus-visible:outline-none sm:text-2xl">
          {{ passo.titulo }}
        </h2>
        <TutorialRichText
          v-if="passo.texto"
          :texto="passo.texto"
          class="m-0 max-w-[700px] text-base leading-relaxed text-ink-2 2xl:max-w-[860px]" />
      </div>
    </div>

    <TutorialTerminalWindow
      v-if="passo.tipo === 'comando' && passo.comando"
      :comando="passo.comando" />

    <figure
      v-else-if="passo.imagem"
      class="m-0 flex flex-col gap-3 rounded-[10px] border border-line bg-soft-2 p-3 sm:p-4">
      <img
        :src="comBase(passo.imagem)"
        :alt="passo.imagemAlt || passo.titulo"
        loading="lazy"
        decoding="async"
        class="mx-auto block h-auto max-h-[560px] w-auto max-w-full rounded-sm 2xl:max-h-[680px]" />
      <img
        v-if="passo.imagemExtra"
        :src="comBase(passo.imagemExtra)"
        :alt="`${passo.imagemAlt || passo.titulo} (continuação)`"
        loading="lazy"
        decoding="async"
        class="mx-auto block h-auto max-h-[560px] w-auto max-w-full rounded-sm 2xl:max-h-[680px]" />
      <figcaption v-if="passo.legendaImagem" class="text-center text-[13px] text-ink-3">
        {{ passo.legendaImagem }}
      </figcaption>
    </figure>

    <div v-if="$slots.rodape" class="border-t border-divider pt-[18px]">
      <slot name="rodape" />
    </div>
  </UiCard>
</template>
