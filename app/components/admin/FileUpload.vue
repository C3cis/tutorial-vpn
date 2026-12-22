<script setup lang="ts">
  const props = defineProps({
    id: { type: String, required: true },
    tipo: { type: String as PropType<'video' | 'imagem'>, required: true },
  })

  const url = defineModel<string>({ required: true })

  const config = {
    video: {
      rota: '/admin/video',
      accept: 'video/mp4,.mp4',
      extensoes: ['.mp4'],
      megas: 300,
      arraste: 'Arraste o vídeo .mp4 aqui',
      limite: 'Um vídeo por vez, até 300 MB',
      grande: 'O vídeo pode ter no máximo 300 MB',
      formato: 'Envie um vídeo .mp4',
      umPorVez: 'Envie um vídeo por vez',
      icone: 'lucide:file-video',
      erro: 'Erro ao enviar o vídeo',
      depois: 'Salve o rascunho e publique para o vídeo aparecer no tutorial.',
      lento: 'Vídeos grandes podem levar alguns minutos.',
      trocar: 'Trocar vídeo',
      enviado: 'Vídeo enviado para o servidor do CBPF',
    },
    imagem: {
      rota: '/admin/imagem',
      accept: 'image/png,image/jpeg,image/webp,.png,.jpg,.jpeg,.webp',
      extensoes: ['.png', '.jpg', '.jpeg', '.webp'],
      megas: 10,
      arraste: 'Arraste a imagem aqui',
      limite: 'PNG, JPG ou WebP, uma por vez, até 10 MB',
      grande: 'A imagem pode ter no máximo 10 MB',
      formato: 'Envie uma imagem PNG, JPG ou WebP',
      umPorVez: 'Envie uma imagem por vez',
      icone: 'lucide:file-image',
      erro: 'Erro ao enviar a imagem',
      depois: 'Salve o passo e publique para a imagem aparecer no tutorial.',
      lento: '',
      trocar: 'Trocar imagem',
      enviado: 'Imagem enviada para o servidor do CBPF',
    },
  } as const

  const prefixo = '/go/arquivo/'

  const { proxy } = useScriptUmamiAnalytics()

  const c = computed(() => config[props.tipo])
  const arrastando = ref(false)
  const enviando = ref('')
  const nomeOriginal = ref<Record<string, string>>({})

  // O nome no S3 ganha "-<milissegundos>" antes da extensão; tirando, sobra o nome que foi enviado.
  const arquivoAtual = computed(() => {
    if (!url.value.startsWith(prefixo)) return ''

    return (
      nomeOriginal.value[url.value] ??
      url.value.slice(prefixo.length).replace(/-\d{13}(?=\.\w+$)/u, '')
    )
  })

  function arquivoValido(arquivo: File): string {
    const nome = arquivo.name.toLowerCase()

    if (!c.value.extensoes.some((e) => nome.endsWith(e))) return c.value.formato
    if (arquivo.size > c.value.megas * 1024 * 1024) return c.value.grande

    return ''
  }

  async function enviar(arquivos: FileList | null | undefined): Promise<void> {
    if (!arquivos?.length || enviando.value) return

    if (arquivos.length > 1) {
      useToast.toast({ titulo: c.value.umPorVez, tipo: 'error' })

      return
    }

    const arquivo = arquivos[0] as File
    const erro = arquivoValido(arquivo)

    if (erro) {
      useToast.toast({ titulo: erro, tipo: 'error' })

      return
    }

    proxy.track(`enviar ${props.tipo}`, {})

    const corpo = new FormData()
    corpo.append('arquivo', arquivo)

    enviando.value = arquivo.name

    const res = await $api<ArquivoEnviadoRes>(c.value.rota, {
      method: 'POST',
      body: corpo,
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, c.value.erro), tipo: 'error' })
    })

    enviando.value = ''

    if (!res) return

    nomeOriginal.value[res.url] = arquivo.name
    url.value = res.url
    useToast.toast({ titulo: res.message, mensagem: c.value.depois })
  }

  async function soltar(evento: DragEvent): Promise<void> {
    arrastando.value = false

    await enviar(evento.dataTransfer?.files)
  }

  async function escolher(evento: Event): Promise<void> {
    const campo = evento.target as HTMLInputElement

    await enviar(campo.files)
    campo.value = ''
  }

  function remover(): void {
    proxy.track(`remover ${props.tipo}`, {})

    url.value = ''
  }
</script>

<template>
  <div
    v-if="enviando"
    class="flex min-h-32 flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-primary-50 p-5 text-center text-[13px]">
    <Icon name="lucide:loader-circle" class="size-6 animate-spin text-primary" aria-hidden="true" />
    <span class="font-semibold text-ink" role="status">Enviando {{ enviando }}…</span>
    <span v-if="c.lento" class="text-xs text-ink-3">{{ c.lento }}</span>
  </div>

  <div
    v-else-if="arquivoAtual"
    class="flex flex-wrap items-center gap-3 rounded-lg border border-line bg-soft-2 p-4">
    <span
      class="grid size-10 shrink-0 place-content-center rounded-md bg-primary-50 text-primary"
      aria-hidden="true">
      <Icon :name="c.icone" class="size-5" />
    </span>
    <span class="flex min-w-0 flex-1 flex-col">
      <span class="truncate text-sm font-semibold text-ink" :title="arquivoAtual">
        {{ arquivoAtual }}
      </span>
      <span class="text-xs text-ink-3">{{ c.enviado }}</span>
    </span>
    <span class="flex gap-2">
      <label
        :for="id"
        class="inline-flex min-h-9 cursor-pointer items-center gap-1.5 rounded-md border border-line-strong bg-surface px-3.5 text-[13px] font-semibold text-ink transition-colors hover:bg-soft has-focus-visible:outline-2 has-focus-visible:outline-primary">
        <Icon name="lucide:replace" class="size-4" aria-hidden="true" />
        {{ c.trocar }}
        <input :id="id" type="file" :accept="c.accept" class="sr-only" @change="escolher" />
      </label>
      <UiButton variant="danger" size="sm" @click="remover">
        <Icon name="lucide:trash-2" class="size-4" aria-hidden="true" />
        Remover
      </UiButton>
    </span>
  </div>

  <label
    v-else
    :for="id"
    class="flex min-h-32 cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed p-5 text-center text-[13px] transition-colors has-focus-visible:outline-2 has-focus-visible:outline-primary"
    :class="
      arrastando
        ? 'border-primary bg-primary-50 text-primary-hover'
        : 'border-line-strong bg-soft-2 text-ink-2 hover:border-primary hover:bg-primary-50'
    "
    @dragenter.prevent="arrastando = true"
    @dragover.prevent="arrastando = true"
    @dragleave.prevent="arrastando = false"
    @drop.prevent="soltar">
    <input :id="id" type="file" :accept="c.accept" class="sr-only" @change="escolher" />
    <Icon name="lucide:upload" class="size-6 text-primary" aria-hidden="true" />
    <span>
      <span class="font-semibold text-ink">{{ c.arraste }}</span>
      ou clique para escolher
    </span>
    <span class="text-xs text-ink-3">{{ c.limite }}</span>
  </label>
</template>
