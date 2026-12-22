<script setup lang="ts">
  const props = defineProps({
    video: { type: Object as PropType<VideoSistema>, required: true },
    nome: { type: String, required: true },
  })

  const fonte = computed(() => fonteVideo(props.video.url))
  const tocando = ref(false)
  const tela = useTemplateRef<HTMLDivElement>('tela')
  const { proxy } = useScriptUmamiAnalytics()

  function tocar(): void {
    tocando.value = true
  }

  async function telaCheia(): Promise<void> {
    proxy.track('video tela cheia', { sistema: props.nome })
    tocando.value = true
    await nextTick()
    // Sem suporte a tela cheia (alguns iPhones), o vídeo só toca no card.
    if (document.fullscreenEnabled) await tela.value?.requestFullscreen()
  }

  watch(
    () => props.video.url,
    () => {
      tocando.value = false
    },
  )
</script>

<template>
  <UiCard as="section" padding="sm" class="flex flex-col gap-3" aria-labelledby="video-titulo">
    <h2 id="video-titulo" class="m-0 text-[15px] font-bold">Vídeo: {{ nome }}</h2>

    <div v-if="!fonte" class="relative aspect-video overflow-hidden rounded-md bg-term-bar">
      <img
        :src="comBase('/video-provisorio.jpg')"
        alt=""
        width="960"
        height="540"
        class="size-full object-cover opacity-80" />
      <span class="absolute inset-0 flex items-center justify-center" aria-hidden="true">
        <span class="flex size-14 items-center justify-center rounded-full bg-primary/90">
          <Icon name="lucide:play" class="ml-0.5 size-[22px] fill-white text-white" />
        </span>
      </span>
      <span
        class="absolute top-2 left-2 rounded-[4px] bg-admin-badge px-1.5 py-0.5 text-[11px] font-bold text-admin-badge-fg">
        Em breve
      </span>
    </div>

    <div v-else ref="tela" class="relative aspect-video overflow-hidden rounded-md bg-term-bar">
      <video
        v-if="fonte.tipo === 'arquivo' && tocando"
        :src="comBase(fonte.url)"
        controls
        autoplay
        class="size-full" />
      <iframe
        v-else-if="tocando"
        :src="urlEmbed(fonte)"
        :title="`Vídeo do tutorial: ${nome}`"
        allowfullscreen
        allow="autoplay; encrypted-media; picture-in-picture; fullscreen"
        referrerpolicy="strict-origin-when-cross-origin"
        class="size-full border-0" />
      <button
        v-else
        type="button"
        :aria-label="`Reproduzir vídeo do tutorial: ${nome}`"
        class="group flex size-full cursor-pointer items-center justify-center border-0 bg-transparent"
        @click="tocar">
        <span
          class="flex size-14 items-center justify-center rounded-full bg-primary transition-colors group-hover:bg-primary-hover">
          <Icon
            name="lucide:play"
            class="ml-0.5 size-[22px] fill-white text-white"
            aria-hidden="true" />
        </span>
      </button>
    </div>

    <div v-if="fonte" class="flex flex-wrap items-center justify-between gap-2">
      <p class="m-0 text-[13px] leading-normal text-ink-2">
        O vídeo mostra todos os passos deste sistema.
      </p>
      <UiButton variant="claro" size="sm" @click="telaCheia">
        <Icon name="lucide:maximize-2" class="size-4" aria-hidden="true" />
        Assistir em tela cheia
      </UiButton>
    </div>
  </UiCard>
</template>
