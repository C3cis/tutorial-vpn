<script setup lang="ts">
  const { data: ovpn, refresh } = await useOvpn()
  const { proxy } = useScriptUmamiAnalytics()

  const link = ref('')
  const pendente = ref<File | null>(null)
  const arrastando = ref(false)
  const salvando = ref(false)

  const enviado = computed(() => Boolean(ovpn.value && !ovpn.value.url.startsWith('https://')))

  watch(link, (valor) => {
    if (valor) pendente.value = null
  })

  function selecionar(arquivos: FileList | null | undefined): void {
    if (!arquivos?.length || salvando.value) return

    if (arquivos.length > 1) {
      useToast.toast({ titulo: 'Envie um arquivo por vez', tipo: 'error' })

      return
    }

    const arquivo = arquivos[0] as File

    if (!arquivo.name.toLowerCase().endsWith('.ovpn')) {
      useToast.toast({ titulo: 'Envie um arquivo .ovpn', tipo: 'error' })

      return
    }

    if (arquivo.size > 1024 * 1024) {
      useToast.toast({ titulo: 'O arquivo .ovpn pode ter no máximo 1 MB', tipo: 'error' })

      return
    }

    link.value = ''
    pendente.value = arquivo
  }

  async function enviarArquivo(arquivo: File): Promise<OvpnEnviadoRes | undefined> {
    proxy.track('enviar ovpn', {})

    const corpo = new FormData()
    corpo.append('arquivo', arquivo)

    const res = await $api<OvpnEnviadoRes>('/admin/ovpn', { method: 'POST', body: corpo }).catch(
      (error: unknown) => {
        useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao enviar o .ovpn'), tipo: 'error' })
      },
    )

    return res ?? undefined
  }

  async function enviarLink(url: string): Promise<OvpnEnviadoRes | undefined> {
    proxy.track('salvar link ovpn', {})

    const res = await $api<OvpnEnviadoRes>('/admin/ovpn', {
      method: 'PUT',
      body: { url },
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao salvar o link'), tipo: 'error' })
    })

    return res ?? undefined
  }

  async function salvar(): Promise<void> {
    if (salvando.value) return

    if (!pendente.value && !urlHttps(link.value)) {
      useToast.toast({ titulo: 'O link precisa começar com https://', tipo: 'error' })

      return
    }

    salvando.value = true

    const res = pendente.value ? await enviarArquivo(pendente.value) : await enviarLink(link.value)

    salvando.value = false

    if (!res) return

    pendente.value = null
    link.value = ''
    useToast.toast({ titulo: res.message, mensagem: 'Já aparece na página pública.' })
    await refresh()
  }

  function soltar(evento: DragEvent): void {
    arrastando.value = false

    selecionar(evento.dataTransfer?.files)
  }

  function escolher(evento: Event): void {
    const campo = evento.target as HTMLInputElement

    selecionar(campo.files)
    campo.value = ''
  }
</script>

<template>
  <section aria-labelledby="ovpn-admin-titulo" class="flex flex-col gap-2">
    <h2
      id="ovpn-admin-titulo"
      class="m-0 px-1 pb-1 text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
      Arquivo .ovpn
    </h2>

    <div class="flex flex-col gap-3 rounded-lg border border-line bg-surface p-3.5">
      <div v-if="ovpn" class="flex items-center gap-3">
        <span
          class="grid size-9 shrink-0 place-content-center rounded-md bg-ok-bg text-ok-fg"
          aria-hidden="true">
          <Icon name="lucide:file-key-2" class="size-4" />
        </span>
        <span class="flex min-w-0 flex-col">
          <a
            :href="comBase(ovpn.url)"
            target="_blank"
            rel="noopener noreferrer"
            class="truncate text-sm font-semibold"
            :title="ovpn.nome">
            {{ ovpn.nome }}
          </a>
          <span class="text-xs text-ink-3">
            {{ enviado ? `Enviado · ${tamanhoArquivo(ovpn.tamanho)}` : 'Link externo' }} ·
            <NuxtTime
              :datetime="ovpn.enviadoEm"
              locale="pt-BR"
              day="2-digit"
              month="2-digit"
              year="numeric" />
          </span>
        </span>
      </div>
      <p v-else class="m-0 flex items-center gap-2 text-[13px] text-warn-fg">
        <Icon name="lucide:circle-alert" class="size-4 shrink-0" aria-hidden="true" />
        Sem arquivo: a página pública mostra “Indisponível no momento”.
      </p>

      <div
        v-if="pendente"
        class="flex min-h-24 items-center gap-3 rounded-lg border-2 border-dashed border-primary bg-primary-50 p-3 text-[13px]"
        @dragover.prevent
        @drop.prevent="soltar">
        <Icon
          :name="salvando ? 'lucide:loader-circle' : 'lucide:file-up'"
          class="size-5 shrink-0 text-primary"
          :class="{ 'animate-spin': salvando }"
          aria-hidden="true" />
        <span class="flex min-w-0 flex-1 flex-col" role="status">
          <span class="truncate font-semibold text-ink" :title="pendente.name">
            {{ pendente.name }}
          </span>
          <span class="text-xs text-ink-3">
            {{
              salvando
                ? 'Enviando…'
                : `${tamanhoArquivo(pendente.size)} · clique em Salvar para publicar`
            }}
          </span>
        </span>
        <UiButton
          size="sm"
          variant="ghost"
          :disabled="salvando"
          aria-label="Descartar arquivo selecionado"
          @click="pendente = null">
          <Icon name="lucide:x" class="size-4" aria-hidden="true" />
        </UiButton>
      </div>
      <label
        v-else
        for="ovpn-arquivo"
        class="flex min-h-24 cursor-pointer flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-dashed p-3 text-center text-[13px] transition-colors has-focus-visible:outline-2 has-focus-visible:outline-primary"
        :class="
          arrastando
            ? 'border-primary bg-primary-50 text-primary-hover'
            : 'border-line-strong bg-soft-2 text-ink-2 hover:border-primary hover:bg-primary-50'
        "
        @dragenter.prevent="arrastando = true"
        @dragover.prevent="arrastando = true"
        @dragleave.prevent="arrastando = false"
        @drop.prevent="soltar">
        <input id="ovpn-arquivo" type="file" accept=".ovpn" class="sr-only" @change="escolher" />
        <Icon name="lucide:upload" class="size-5 text-primary" aria-hidden="true" />
        <span>
          <span class="font-semibold text-ink">
            {{ ovpn ? 'Arraste a nova versão' : 'Arraste o .ovpn aqui' }}
          </span>
          ou clique
        </span>
      </label>

      <form class="flex flex-col gap-1.5" @submit.prevent="salvar">
        <UiLabel for="ovpn-link">Ou use um link</UiLabel>
        <div class="flex gap-2">
          <UiInput
            id="ovpn-link"
            v-model="link"
            type="url"
            inputmode="url"
            placeholder="https://"
            class="min-w-0 flex-1" />
          <UiButton
            type="submit"
            size="sm"
            :variant="pendente ? 'primary' : 'secondary'"
            :disabled="(!link && !pendente) || salvando">
            {{ salvando ? 'Salvando…' : 'Salvar' }}
          </UiButton>
        </div>
      </form>
    </div>
  </section>
</template>
