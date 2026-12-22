<script setup lang="ts">
  defineProps({
    nome: { type: String, required: true },
    erros: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
  })

  const model = defineModel<SistemaSchema>({ required: true })

  const previa = computed<VideoSistema>(() => ({ url: model.value.videoUrl.trim() }))
  const temVideo = computed(() => videoValido(previa.value.url))
</script>

<template>
  <UiCard as="section" padding="lg" class="flex flex-col gap-4" aria-labelledby="video-tutorial">
    <AdminSectionTitle id="video-tutorial" icone="lucide:clapperboard" titulo="Vídeo de tutorial" />

    <div class="flex flex-wrap gap-5">
      <div class="flex min-w-0 flex-[999_1_320px] flex-col gap-3.5">
        <AdminField
          v-if="!arquivoEnviado(model.videoUrl)"
          id="video-url"
          label="Endereço do vídeo"
          dica="Link do YouTube, do Vimeo ou de um .mp4 do servidor do CBPF"
          :erro="erros.videoUrl">
          <UiInput
            id="video-url"
            v-model="model.videoUrl"
            mono
            placeholder="https://www.youtube.com/watch?v=…"
            :invalid="Boolean(erros.videoUrl)"
            :describedby="erros.videoUrl ? 'video-url-erro' : 'video-url-dica'" />
        </AdminField>

        <div
          v-if="!arquivoEnviado(model.videoUrl)"
          class="flex items-center gap-3 text-xs font-semibold text-ink-3 uppercase">
          <span class="h-px flex-1 bg-line" aria-hidden="true" />
          ou envie o arquivo
          <span class="h-px flex-1 bg-line" aria-hidden="true" />
        </div>

        <AdminFileUpload id="video-arquivo" v-model="model.videoUrl" tipo="video" />
      </div>

      <div class="flex flex-[1_1_260px] flex-col gap-2">
        <span class="text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
          Prévia no tutorial
        </span>
        <TutorialVideoCard v-if="temVideo" :video="previa" :nome="nome" class="bg-soft-2" />
        <div
          v-else
          class="flex aspect-video flex-col items-center justify-center gap-2 rounded-lg border border-dashed border-line-strong bg-soft-2 p-4 text-center text-[13px] text-ink-3">
          <Icon name="lucide:video-off" class="size-6" aria-hidden="true" />
          Sem vídeo válido: o card não aparece no tutorial.
        </div>
      </div>
    </div>
  </UiCard>
</template>
