<script setup lang="ts">
  import { getDotPath, safeParse } from 'valibot'

  definePageMeta({ layout: 'admin' })

  const route = useRoute()
  const { proxy } = useScriptUmamiAnalytics()
  const { sistemaSchema } = useSistemaSchema()

  useSeoMeta({ title: 'Links e vídeos · Administração' })

  const { data: sistemas, refresh: atualizarLista } = await useApi<SistemaResumo[]>(
    '/admin/sistemas',
    { default: () => [] },
  )

  const chave = computed(() => {
    const pedido = typeof route.query.sistema === 'string' ? route.query.sistema : ''

    return sistemas.value.some((s) => s.chave === pedido)
      ? pedido
      : (sistemas.value[0]?.chave ?? '')
  })

  const { data: rascunho, refresh: atualizarRascunho } = await useApi<SistemaRascunho>(
    () => `/admin/sistema/${chave.value}`,
    { immediate: Boolean(chave.value), watch: [chave] },
  )

  const form = ref<SistemaSchema>(paraForm(rascunho.value))
  const original = ref(JSON.stringify(form.value))
  const salvando = ref(false)
  const publicando = ref(false)
  const confirmarPublicar = ref(false)
  const confirmarTroca = ref(false)
  const trocaPendente = ref('')

  const sujo = computed(() => JSON.stringify(form.value) !== original.value)

  const erros = computed(() => {
    const resultado = safeParse(sistemaSchema, form.value)
    const mapa: Record<string, string> = {}

    if (resultado.success) return mapa

    for (const issue of resultado.issues) {
      const caminho = getDotPath(issue)

      if (caminho && !mapa[caminho]) mapa[caminho] = issue.message
    }

    return mapa
  })

  const situacao = computed(() => {
    if (sujo.value) return 'Alterações não salvas'
    if (rascunho.value?.pendente) return 'Rascunho salvo, ainda não publicado'

    return 'Sem alterações desde a publicação'
  })

  const sistemaSelecionado = computed({
    get: () => chave.value,
    set: (nova: string) => {
      if (nova === chave.value) return

      if (sujo.value) {
        trocaPendente.value = nova
        confirmarTroca.value = true

        return
      }

      void trocar(nova)
    },
  })

  const { confirmarSaida, sair } = useAlteracoesPendentes(sujo)

  watch(rascunho, (r) => {
    form.value = paraForm(r)
    original.value = JSON.stringify(form.value)
  })

  function paraForm(r: SistemaRascunho | undefined): SistemaSchema {
    return {
      versaoConferida: r?.versaoConferida ?? '',
      conferidoEm: r?.conferidoEm ?? '',
      videoUrl: r?.videoUrl ?? '',
      links: (r?.links ?? []).map((l) => ({ chave: l.chave, rotulo: l.rotulo, url: l.url })),
    }
  }

  async function trocar(nova: string): Promise<void> {
    await navigateTo({ query: { sistema: nova } }, { replace: true })
  }

  async function descartarETrocar(): Promise<void> {
    original.value = JSON.stringify(form.value)
    await trocar(trocaPendente.value)
  }

  async function salvar(): Promise<boolean> {
    proxy.track('salvar rascunho', { sistema: chave.value })

    const body = safeParse(sistemaSchema, form.value)

    if (!body.success) {
      useToast.toast({ titulo: body.issues[0]?.message ?? 'Confira os campos', tipo: 'error' })

      return false
    }

    salvando.value = true

    const res = await $api<GoRes>(`/admin/sistema/${chave.value}`, {
      method: 'PUT',
      body: body.output,
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao salvar o rascunho'), tipo: 'error' })
    })

    salvando.value = false

    if (!res) return false

    useToast.toast({ titulo: res.message })
    await Promise.all([atualizarRascunho(), atualizarLista()])

    return true
  }

  async function publicar(): Promise<void> {
    proxy.track('publicar sistema', { sistema: chave.value })

    if (sujo.value && !(await salvar())) return

    publicando.value = true

    const res = await $api<GoRes>(`/admin/sistema/${chave.value}/publicar`, {
      method: 'POST',
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao publicar'), tipo: 'error' })
    })

    publicando.value = false

    if (!res) return

    useToast.toast({ titulo: res.message })
    await Promise.all([atualizarRascunho(), atualizarLista()])
  }
</script>

<template>
  <div class="flex flex-wrap items-start gap-6">
    <div class="flex w-full flex-[1_1_260px] flex-col gap-6 lg:max-w-[300px]">
      <AdminOvpn />
      <AdminSystemList v-model="sistemaSelecionado" :sistemas="sistemas" />
    </div>

    <div v-if="rascunho" class="flex min-w-0 flex-[999_1_560px] flex-col gap-4">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div class="flex flex-col gap-1">
          <h1 class="m-0 text-[26px] font-bold">{{ rascunho.nome }}</h1>
          <p class="m-0 text-sm text-ink-3" aria-live="polite">
            <template v-if="rascunho.publicadoEm">
              Publicado em
              <NuxtTime
                :datetime="rascunho.publicadoEm"
                locale="pt-BR"
                day="2-digit"
                month="2-digit"
                year="numeric"
                hour="2-digit"
                minute="2-digit" />
              por {{ rascunho.publicadoPor }}
            </template>
            <template v-else>Nunca publicado</template>
            ·
            <span :class="sujo || rascunho.pendente ? 'font-semibold text-warn-fg' : ''">
              {{ situacao }}
            </span>
          </p>
        </div>
        <div class="flex gap-2.5">
          <UiButton variant="secondary" :disabled="!sujo || salvando" @click="salvar">
            {{ salvando ? 'Salvando…' : 'Salvar rascunho' }}
          </UiButton>
          <UiButton
            :disabled="publicando || (!sujo && !rascunho.pendente)"
            @click="confirmarPublicar = true">
            {{ publicando ? 'Publicando…' : 'Publicar' }}
          </UiButton>
        </div>
      </div>

      <AdminLinksForm v-model="form" :links="rascunho.links" :erros="erros" />
      <AdminVideoForm v-model="form" :nome="rascunho.nome" :erros="erros" />
    </div>

    <UiAlertDialog
      v-model="confirmarPublicar"
      :titulo="`Publicar o ${rascunho?.nome ?? 'sistema'}?`"
      descricao="A página pública passa a mostrar esta versão, com os passos, links e vídeo do rascunho. A publicação fica registrada no histórico."
      confirmar="Publicar"
      @confirmar="publicar" />

    <UiAlertDialog
      v-model="confirmarTroca"
      titulo="Descartar as alterações?"
      descricao="As alterações deste sistema ainda não foram salvas. Se trocar de sistema agora, elas se perdem."
      confirmar="Descartar e trocar"
      cancelar="Continuar editando"
      perigo
      @confirmar="descartarETrocar" />

    <UiAlertDialog
      v-model="confirmarSaida"
      titulo="Sair sem salvar?"
      descricao="As alterações deste sistema ainda não foram salvas. Se sair agora, elas se perdem."
      confirmar="Sair sem salvar"
      cancelar="Continuar editando"
      perigo
      @confirmar="sair" />
  </div>
</template>
