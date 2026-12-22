<script setup lang="ts">
  const props = defineProps({
    editor: { type: Object as PropType<EditorTutorial>, required: true },
    variante: { type: Object as PropType<VarianteResumo>, required: true },
    multiplas: { type: Boolean, default: false },
  })

  const emit = defineEmits<{ salvo: [] }>()

  const aberto = defineModel<boolean>({ default: false })

  const { proxy } = useScriptUmamiAnalytics()

  // O tutorial independente tem título e texto próprios; as outras seções têm o aviso no topo.
  const independente = computed(() => props.variante.chave === 'terminal')
  const temAviso = computed(() => !independente.value && props.variante.chave !== 'comum')
  const temSecao = computed(() => props.multiplas || independente.value)

  const form = ref({ requisito: '', introducao: '', rotulo: '', titulo: '', texto: '', aviso: '' })
  const original = ref('')
  const salvando = ref(false)

  const sujo = computed(() => JSON.stringify(form.value) !== original.value)

  watch(
    () => [props.editor, props.variante] as const,
    ([e, v]) => {
      form.value = {
        requisito: e.requisito,
        introducao: e.introducao,
        rotulo: v.rotulo,
        titulo: v.titulo,
        texto: v.texto,
        aviso: v.aviso,
      }
      original.value = JSON.stringify(form.value)
    },
    { immediate: true },
  )

  async function salvar(): Promise<void> {
    if (!form.value.requisito.trim()) {
      useToast.toast({ titulo: 'Preencha o subtítulo do sistema', tipo: 'error' })

      return
    }

    proxy.track('salvar textos', { sistema: props.editor.sistema })
    salvando.value = true

    const res = await $api<GoRes>(
      `/admin/tutorial/${props.editor.sistema}/${props.variante.chave}`,
      { method: 'PUT', body: form.value },
    ).catch((error: unknown) => {
      useToast.toast({ titulo: mensagemDeErro(error, 'Erro ao salvar os textos'), tipo: 'error' })
    })

    salvando.value = false

    if (!res) return

    useToast.toast({ titulo: res.message, mensagem: 'Publique para aparecer no tutorial.' })
    aberto.value = false
    emit('salvo')
  }
</script>

<template>
  <UiCard as="section" class="flex flex-col gap-4" aria-labelledby="textos-titulo">
    <div class="flex items-start justify-between gap-3">
      <div class="flex flex-col gap-0.5">
        <h2 id="textos-titulo" class="m-0 text-[15px] font-bold">Títulos e avisos</h2>
        <p class="m-0 text-xs text-ink-3">
          O título “VPN no {{ editor.nome }}” é fixo; o resto você edita aqui.
        </p>
      </div>
      <UiButton variant="ghost" size="sm" class="-mt-1 -mr-2 shrink-0 px-2" @click="aberto = false">
        <Icon name="lucide:x" class="size-4" aria-hidden="true" />
        <span class="sr-only">Fechar títulos e avisos</span>
      </UiButton>
    </div>

    <form class="flex flex-col gap-5" @submit.prevent="salvar">
      <fieldset class="m-0 flex flex-col gap-4 border-0 p-0">
        <legend class="mb-3 p-0 text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
          Cabeçalho do {{ editor.nome }}
        </legend>
        <AdminField
          id="textos-requisito"
          label="Subtítulo"
          :dica="`Aparece depois do título: VPN no ${editor.nome} · ${form.requisito || '…'}`">
          <UiInput id="textos-requisito" v-model="form.requisito" />
        </AdminField>
        <AdminField id="textos-introducao" label="Texto de abertura" dica="Opcional">
          <UiTextarea id="textos-introducao" v-model="form.introducao" :rows="3" />
        </AdminField>
        <AdminField
          v-if="temAviso && !multiplas"
          id="textos-aviso"
          label="Aviso"
          dica="Opcional: aparece em destaque no topo do tutorial. Deixe vazio para não mostrar.">
          <UiTextarea id="textos-aviso" v-model="form.aviso" :rows="2" />
        </AdminField>
      </fieldset>

      <fieldset
        v-if="temSecao"
        class="m-0 flex flex-col gap-4 border-0 border-t border-divider p-0 pt-5">
        <legend
          class="float-left mb-3 w-full p-0 text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
          Seção {{ variante.rotulo || variante.chave }}
        </legend>
        <AdminField
          v-if="multiplas"
          id="textos-rotulo"
          label="Nome da seção"
          dica="Aparece nas abas do admin e do tutorial">
          <UiInput id="textos-rotulo" v-model="form.rotulo" />
        </AdminField>
        <template v-if="independente">
          <AdminField id="textos-titulo-pagina" label="Título na página">
            <UiInput id="textos-titulo-pagina" v-model="form.titulo" />
          </AdminField>
          <AdminField id="textos-texto" label="Texto de abertura da seção">
            <UiTextarea id="textos-texto" v-model="form.texto" :rows="3" />
          </AdminField>
        </template>
        <AdminField
          v-if="temAviso"
          id="textos-aviso"
          label="Aviso desta seção"
          dica="Opcional: aparece em destaque no topo do tutorial. Deixe vazio para não mostrar.">
          <UiTextarea id="textos-aviso" v-model="form.aviso" :rows="2" />
        </AdminField>
      </fieldset>

      <div class="flex justify-end gap-2">
        <UiButton variant="secondary" size="sm" @click="aberto = false">Cancelar</UiButton>
        <UiButton type="submit" size="sm" :disabled="!sujo || salvando">
          {{ salvando ? 'Salvando…' : 'Salvar' }}
        </UiButton>
      </div>
    </form>
  </UiCard>
</template>
