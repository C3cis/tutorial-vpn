<script setup lang="ts">
  const props = defineProps({
    etapas: { type: Array as PropType<string[]>, default: () => [] },
    erros: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
    numero: { type: Number, required: true },
    novo: { type: Boolean, default: false },
    sujo: { type: Boolean, default: false },
    salvando: { type: Boolean, default: false },
  })

  const model = defineModel<PassoSchema>({ required: true })

  const emit = defineEmits<(event: 'salvar' | 'descartar' | 'excluir') => void>()

  const confirmarExclusao = ref(false)

  const opcoesEtapa = computed<UiOpcao[]>(() => props.etapas.map((e) => ({ value: e, label: e })))
  const tipos: UiOpcao[] = [
    { value: 'imagem', label: 'Captura de tela', icon: 'lucide:image' },
    { value: 'comando', label: 'Comando', icon: 'lucide:terminal' },
  ]
  const prompts: UiOpcao[] = [
    { value: '$', label: '$ usuário comum' },
    { value: '#', label: '# root (administrador)' },
  ]
  const etiquetas: UiOpcao[] = [
    { value: 'LEITURA', label: 'LEITURA · só consulta' },
    { value: 'ALTERA', label: 'ALTERA · muda o sistema' },
  ]

  const tipo = computed({
    get: () => model.value.tipo,
    set: (valor: string) => {
      if (valor === 'imagem' || valor === 'comando') model.value.tipo = valor
    },
  })
</script>

<template>
  <UiCard as="section" padding="lg" class="flex flex-col gap-4" aria-labelledby="form-passo">
    <div class="flex items-center justify-between gap-2">
      <h1 id="form-passo" class="m-0 text-lg font-bold">
        {{ novo ? 'Novo passo' : `Editar passo ${numero}` }}
      </h1>
      <UiButton v-if="!novo" variant="danger" size="sm" @click="confirmarExclusao = true">
        <Icon name="lucide:trash-2" class="size-3.5" aria-hidden="true" />
        Excluir passo
      </UiButton>
    </div>

    <div class="flex flex-wrap gap-3">
      <AdminField id="passo-etapa" label="Etapa" :erro="erros.etapa" class="flex-[1_1_160px]">
        <UiSelect id="passo-etapa" v-model="model.etapa" :items="opcoesEtapa" />
      </AdminField>
      <div class="flex flex-[1_1_240px] flex-col gap-1.5">
        <span class="text-sm font-semibold" aria-hidden="true">Tipo de conteúdo</span>
        <UiToggleGroup v-model="tipo" :items="tipos" label="Tipo de conteúdo" />
      </div>
    </div>

    <AdminField id="passo-titulo" label="Título" :erro="erros.titulo">
      <UiInput id="passo-titulo" v-model="model.titulo" :invalid="Boolean(erros.titulo)" />
    </AdminField>

    <AdminField
      id="passo-texto"
      label="Explicação"
      dica="Use **assim** para destacar em negrito o que a pessoa deve clicar. HTML não é aceito."
      :erro="erros.texto">
      <UiTextarea id="passo-texto" v-model="model.texto" :rows="4" />
    </AdminField>

    <div class="flex flex-col gap-3.5 border-t border-divider pt-4">
      <template v-if="model.tipo === 'comando'">
        <div class="flex flex-wrap gap-3">
          <AdminField id="passo-prompt" label="Usuário" class="flex-[0_1_220px]">
            <UiSelect id="passo-prompt" v-model="model.comando.prompt" :items="prompts" />
          </AdminField>
          <AdminField id="passo-etiqueta" label="Etiqueta" class="flex-[0_1_240px]">
            <UiSelect id="passo-etiqueta" v-model="model.comando.etiqueta" :items="etiquetas" />
          </AdminField>
        </div>
        <AdminField id="passo-comando" label="Comando" :erro="erros['comando.texto']">
          <UiInput
            id="passo-comando"
            v-model="model.comando.texto"
            mono
            :invalid="Boolean(erros['comando.texto'])" />
        </AdminField>
        <AdminCommandParts v-model="model.comando.partes" :erros="erros" />
      </template>
      <AdminImageFields v-else v-model="model" :erros="erros" />
    </div>

    <div class="flex flex-wrap justify-end gap-2.5 border-t border-divider pt-4">
      <UiButton variant="secondary" :disabled="!sujo || salvando" @click="emit('descartar')">
        Descartar alterações
      </UiButton>
      <UiButton :disabled="(!sujo && !novo) || salvando" @click="emit('salvar')">
        {{ salvando ? 'Salvando…' : novo ? 'Criar passo' : 'Salvar passo' }}
      </UiButton>
    </div>

    <UiAlertDialog
      v-model="confirmarExclusao"
      :titulo="`Excluir “${model.titulo}”?`"
      descricao="O passo sai do rascunho. A página pública só muda quando o sistema for publicado. A exclusão fica registrada no histórico."
      confirmar="Excluir passo"
      perigo
      @confirmar="emit('excluir')" />
  </UiCard>
</template>
