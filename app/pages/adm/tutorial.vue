<script setup lang="ts">
  import { getDotPath, safeParse } from 'valibot'

  definePageMeta({ layout: 'admin' })

  const route = useRoute()
  const { proxy } = useScriptUmamiAnalytics()
  const { passoSchema } = usePassoSchema()

  useSeoMeta({ title: 'Editar tutorial · Administração' })

  const NOVO = 'novo'
  const EXTRA = 'terminal'

  function query(nome: string): string {
    const valor = route.query[nome]

    return typeof valor === 'string' ? valor : ''
  }

  const { data: sistemas } = await useApi<SistemaResumo[]>('/admin/sistemas', {
    default: () => [],
  })

  const sistemaAtual = computed(() => {
    const pedido = query('sistema')

    return sistemas.value.some((s) => s.chave === pedido)
      ? pedido
      : (sistemas.value[0]?.chave ?? '')
  })

  const { data: editor, refresh } = await useApi<EditorTutorial>(
    () => `/admin/tutorial/${sistemaAtual.value}`,
    {
      query: { variante: computed(() => query('variante')) },
      immediate: Boolean(sistemaAtual.value),
      watch: [sistemaAtual],
    },
  )

  const passos = computed(() => editor.value?.passos ?? [])

  const selecionado = computed(() => {
    const pedido = query('passo')

    if (pedido === NOVO) return NOVO

    return passos.value.some((p) => p.id === pedido) ? pedido : (passos.value[0]?.id ?? NOVO)
  })

  const varianteAtual = computed(() =>
    editor.value?.variantes.find((v) => v.chave === editor.value?.variante),
  )

  const variantesDoSistema = computed(() => editor.value?.variantes ?? [])
  const podeAdicionarExtra = computed(
    () =>
      variantesDoSistema.value.length > 0 &&
      !variantesDoSistema.value.some((v) => v.chave === 'padrao' || v.chave === EXTRA),
  )
  const noExtra = computed(() => varianteAtual.value?.chave === EXTRA)

  const passoAtual = computed(() => passos.value.find((p) => p.id === selecionado.value))
  const novo = computed(() => selecionado.value === NOVO)
  const numero = computed(() =>
    novo.value
      ? passos.value.length + 1
      : passos.value.findIndex((p) => p.id === selecionado.value) + 1,
  )

  const form = ref<PassoSchema>(passoParaForm(undefined, ''))
  const original = ref('')
  const salvando = ref(false)
  const publicando = ref(false)
  const confirmarPublicar = ref(false)
  const confirmarTroca = ref(false)
  const editarSecao = ref(false)
  const confirmarExcluirExtra = ref(false)
  const trocaPendente = ref<Record<string, string>>({})

  const sujo = computed(() => JSON.stringify(form.value) !== original.value)

  const erros = computed(() => {
    const resultado = safeParse(passoSchema, form.value)
    const mapa: Record<string, string> = {}

    if (resultado.success) return mapa

    for (const issue of resultado.issues) {
      const caminho = getDotPath(issue)

      if (caminho && !mapa[caminho]) mapa[caminho] = issue.message
    }

    return mapa
  })

  const previa = computed(() => formParaPrevia(form.value, selecionado.value))

  const status = computed(() => {
    if (sujo.value) return { texto: 'Alteração não salva', classe: 'bg-warn-bg text-warn-fg' }
    if (editor.value?.pendente) {
      return { texto: 'Rascunho não publicado', classe: 'bg-warn-bg text-warn-fg' }
    }

    return { texto: 'Sem alterações', classe: 'bg-ok-bg text-ok-fg' }
  })

  const opcoesSistema = computed<UiOpcao[]>(() =>
    sistemas.value.map((s) => ({ value: s.chave, label: s.nome, icon: iconeSistema(s.chave) })),
  )
  const opcoesVariante = computed<UiOpcao[]>(() =>
    (editor.value?.variantes ?? []).map((v) => ({
      value: v.chave,
      label: v.rotulo || v.chave,
      marcas: marcasVariante(v.chave),
    })),
  )

  const sistemaSelecionado = computed({
    get: () => sistemaAtual.value,
    set: (chave: string) => {
      pedirTroca({ sistema: chave })
    },
  })

  const varianteSelecionada = computed({
    get: () => editor.value?.variante ?? '',
    set: (chave: string) => {
      pedirTroca({ sistema: sistemaAtual.value, variante: chave })
    },
  })

  const { confirmarSaida, sair } = useAlteracoesPendentes(sujo)

  watch(
    [
      selecionado,
      (): string => editor.value?.variante ?? '',
      (): string => editor.value?.sistema ?? '',
    ],
    () => {
      carregarForm()
    },
    { immediate: true },
  )

  function carregarForm(): void {
    const etapaPadrao = passos.value.at(-1)?.etapa ?? editor.value?.etapas[0] ?? ''

    form.value = passoParaForm(passoAtual.value, etapaPadrao)
    original.value = JSON.stringify(form.value)
  }

  function pedirTroca(destino: Record<string, string>): void {
    if (sujo.value) {
      trocaPendente.value = destino
      confirmarTroca.value = true

      return
    }

    void ir(destino)
  }

  async function ir(destino: Record<string, string>): Promise<void> {
    await navigateTo({ query: destino }, { replace: true })
  }

  async function descartarETrocar(): Promise<void> {
    original.value = JSON.stringify(form.value)
    await ir(trocaPendente.value)
  }

  function selecionar(id: string): void {
    if (id === selecionado.value) return

    pedirTroca({ sistema: sistemaAtual.value, variante: editor.value?.variante ?? '', passo: id })
  }

  function adicionar(): void {
    proxy.track('adicionar passo', { sistema: sistemaAtual.value })
    pedirTroca({ sistema: sistemaAtual.value, variante: editor.value?.variante ?? '', passo: NOVO })
  }

  async function salvar(): Promise<void> {
    proxy.track(novo.value ? 'criar passo' : 'salvar passo', { sistema: sistemaAtual.value })

    const resultado = safeParse(passoSchema, form.value)

    if (!resultado.success) {
      useToast.toast({ titulo: resultado.issues[0]?.message ?? 'Confira os campos', tipo: 'error' })

      return
    }

    salvando.value = true

    const id = novo.value ? await criar() : await atualizar()

    salvando.value = false

    if (!id) return

    await refresh()

    if (id !== selecionado.value) {
      original.value = JSON.stringify(form.value)
      await ir({ sistema: sistemaAtual.value, variante: editor.value?.variante ?? '', passo: id })
    }

    carregarForm()
  }

  async function criar(): Promise<string> {
    const res = await $api<GoRes & { id: string }>(
      `/admin/tutorial/${sistemaAtual.value}/${editor.value?.variante ?? ''}/passo`,
      { method: 'POST', body: formParaDados(form.value) },
    ).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao criar o passo'), tipo: 'error' })
    })

    if (!res) return ''

    useToast.toast({ titulo: res.message })

    return res.id
  }

  async function atualizar(): Promise<string> {
    const res = await $api<GoRes>(`/admin/passo/${selecionado.value}`, {
      method: 'PUT',
      body: formParaDados(form.value),
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao salvar o passo'), tipo: 'error' })
    })

    if (!res) return ''

    useToast.toast({ titulo: res.message })

    return selecionado.value
  }

  async function excluir(): Promise<void> {
    proxy.track('excluir passo', { sistema: sistemaAtual.value })

    const indice = passos.value.findIndex((p) => p.id === selecionado.value)
    const vizinho = passos.value[indice + 1]?.id ?? passos.value[indice - 1]?.id ?? NOVO

    const res = await $api<GoRes>(`/admin/passo/${selecionado.value}`, { method: 'DELETE' }).catch(
      (error: unknown) => {
        useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao excluir o passo'), tipo: 'error' })
      },
    )

    if (!res) return

    useToast.toast({ titulo: res.message })
    original.value = JSON.stringify(form.value)
    await refresh()
    await ir({
      sistema: sistemaAtual.value,
      variante: editor.value?.variante ?? '',
      passo: vizinho,
    })
  }

  async function mover(id: string, delta: number): Promise<void> {
    proxy.track('reordenar passos', { sistema: sistemaAtual.value })

    const ids = passos.value.map((p) => p.id)
    const de = ids.indexOf(id)
    const para = de + delta

    if (de === -1 || para < 0 || para >= ids.length) return

    ids.splice(para, 0, ...ids.splice(de, 1))

    const res = await $api<GoRes>(
      `/admin/tutorial/${sistemaAtual.value}/${editor.value?.variante ?? ''}/ordem`,
      { method: 'PUT', body: { ids } },
    ).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao reordenar'), tipo: 'error' })
    })

    if (res) await refresh()
  }

  async function adicionarExtra(): Promise<void> {
    proxy.track('adicionar tutorial extra', { sistema: sistemaAtual.value })

    const res = await $api<GoRes>(`/admin/tutorial/${sistemaAtual.value}/extra`, {
      method: 'POST',
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao adicionar'), tipo: 'error' })
    })

    if (!res) return

    useToast.toast({ titulo: res.message, mensagem: 'Agora adicione os passos dele.' })
    pedirTroca({ sistema: sistemaAtual.value, variante: EXTRA })
    await refresh()
  }

  async function excluirExtra(): Promise<void> {
    proxy.track('excluir tutorial extra', { sistema: sistemaAtual.value })

    const res = await $api<GoRes>(`/admin/tutorial/${sistemaAtual.value}/extra`, {
      method: 'DELETE',
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao excluir'), tipo: 'error' })
    })

    if (!res) return

    useToast.toast({ titulo: res.message, mensagem: 'Publique para tirar do tutorial.' })
    original.value = JSON.stringify(form.value)
    editarSecao.value = false
    await ir({ sistema: sistemaAtual.value })
    await refresh()
  }

  async function publicar(): Promise<void> {
    proxy.track('publicar sistema', { sistema: sistemaAtual.value })

    publicando.value = true

    const res = await $api<GoRes>(`/admin/sistema/${sistemaAtual.value}/publicar`, {
      method: 'POST',
    }).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao publicar'), tipo: 'error' })
    })

    publicando.value = false

    if (!res) return

    useToast.toast({ titulo: res.message })
    await refresh()
  }
</script>

<template>
  <div class="flex flex-col gap-[18px]">
    <div class="flex flex-col gap-3">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <UiToggleGroup v-model="sistemaSelecionado" :items="opcoesSistema" label="Sistema" />
        <div class="flex items-center gap-2.5">
          <span
            :class="['rounded-full px-3 py-1.5 text-xs font-semibold', status.classe]"
            aria-live="polite">
            {{ status.texto }}
          </span>
          <UiButton
            :disabled="publicando || sujo || !editor?.pendente"
            @click="confirmarPublicar = true">
            {{ publicando ? 'Publicando…' : 'Publicar alterações' }}
          </UiButton>
        </div>
      </div>

      <div
        v-if="editor"
        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 rounded-lg border border-line bg-surface px-3 py-2">
        <div class="flex min-w-0 flex-wrap items-center gap-3">
          <span class="text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
            {{ opcoesVariante.length > 1 ? 'Seção' : `Tutorial do ${editor.nome}` }}
          </span>
          <UiToggleGroup
            v-if="opcoesVariante.length > 1"
            v-model="varianteSelecionada"
            :items="opcoesVariante"
            label="Seção" />
        </div>
        <div class="flex flex-wrap items-center gap-1">
          <UiButton
            v-if="varianteAtual"
            variant="ghost"
            size="sm"
            class="text-primary-hover"
            :aria-expanded="editarSecao"
            @click="editarSecao = !editarSecao">
            <Icon name="lucide:settings-2" class="size-4" aria-hidden="true" />
            Editar títulos e avisos
          </UiButton>
          <UiButton
            v-if="podeAdicionarExtra"
            variant="ghost"
            size="sm"
            class="text-primary-hover"
            @click="adicionarExtra">
            <Icon name="lucide:plus" class="size-4" aria-hidden="true" />
            Adicionar tutorial extra
          </UiButton>
          <UiButton
            v-if="noExtra"
            variant="ghost"
            size="sm"
            class="text-danger-fg hover:text-danger-fg"
            @click="confirmarExcluirExtra = true">
            <Icon name="lucide:trash-2" class="size-4" aria-hidden="true" />
            Excluir tutorial extra
          </UiButton>
        </div>
      </div>
    </div>

    <AdminSectionForm
      v-if="editor && varianteAtual && editarSecao"
      :key="`${editor.sistema}/${varianteAtual.chave}`"
      v-model="editarSecao"
      :editor="editor"
      :variante="varianteAtual"
      :multiplas="opcoesVariante.length > 1"
      @salvo="refresh" />

    <div v-if="editor" class="flex flex-wrap items-start gap-5">
      <AdminStepList
        :passos="passos"
        :atual="selecionado"
        :nome="editor.nome"
        :novo="novo"
        class="w-full flex-[1_1_260px] lg:max-w-[300px]"
        @selecionar="selecionar"
        @mover="mover"
        @adicionar="adicionar" />

      <AdminStepForm
        v-model="form"
        :etapas="editor.etapas"
        :erros="erros"
        :numero="numero"
        :novo="novo"
        :sujo="sujo"
        :salvando="salvando"
        class="min-w-0 flex-[999_1_420px]"
        @salvar="salvar"
        @descartar="carregarForm"
        @excluir="excluir" />

      <section
        aria-labelledby="previa-titulo"
        class="flex min-w-0 flex-[999_1_420px] flex-col gap-2.5">
        <h2 id="previa-titulo" class="m-0 text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
          Prévia · como fica no tutorial
        </h2>
        <TutorialStepCard
          :passo="previa"
          :numero="numero"
          :total="passos.length + (novo ? 1 : 0)" />
      </section>
    </div>

    <UiAlertDialog
      v-model="confirmarExcluirExtra"
      titulo="Excluir o tutorial extra?"
      :descricao="`Os ${passos.length} passos dele saem do rascunho. Ele continua na página pública até você publicar.`"
      confirmar="Excluir tutorial extra"
      perigo
      @confirmar="excluirExtra" />

    <UiAlertDialog
      v-model="confirmarPublicar"
      :titulo="`Publicar o ${editor?.nome ?? 'sistema'}?`"
      descricao="A página pública passa a mostrar o rascunho inteiro deste sistema: passos de todas as variantes, links e vídeo. A publicação fica registrada no histórico."
      confirmar="Publicar"
      @confirmar="publicar" />

    <UiAlertDialog
      v-model="confirmarTroca"
      titulo="Descartar as alterações?"
      descricao="O passo aberto tem alterações que ainda não foram salvas. Se trocar agora, elas se perdem."
      confirmar="Descartar e trocar"
      cancelar="Continuar editando"
      perigo
      @confirmar="descartarETrocar" />

    <UiAlertDialog
      v-model="confirmarSaida"
      titulo="Sair sem salvar?"
      descricao="O passo aberto tem alterações que ainda não foram salvas. Se sair agora, elas se perdem."
      confirmar="Sair sem salvar"
      cancelar="Continuar editando"
      perigo
      @confirmar="sair" />
  </div>
</template>
