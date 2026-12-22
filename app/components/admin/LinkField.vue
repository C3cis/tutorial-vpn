<script setup lang="ts">
  const props = defineProps({
    indice: { type: Number, required: true },
    dica: { type: String, default: '' },
    erroRotulo: { type: String, default: '' },
    erroUrl: { type: String, default: '' },
  })

  defineEmits<{ remover: [] }>()

  const rotulo = defineModel<string>('rotulo', { required: true })
  const url = defineModel<string>('url', { required: true })

  const id = computed(() => `link-${props.indice}`)
  const descricao = computed(() => `${id.value}-url-${props.erroUrl ? 'erro' : 'dica'}`)
  const valida = computed(() => urlHttps(url.value))
  const nome = computed(() => rotulo.value || `Link ${props.indice + 1}`)
</script>

<template>
  <div class="flex flex-col gap-3 rounded-lg border border-line bg-soft-2 p-4">
    <div class="flex items-end gap-2">
      <AdminField
        :id="`${id}-rotulo`"
        label="Nome do botão"
        :erro="erroRotulo"
        class="min-w-0 flex-1">
        <UiInput
          :id="`${id}-rotulo`"
          v-model="rotulo"
          placeholder="Ex.: Download para Mac"
          :invalid="Boolean(erroRotulo)" />
      </AdminField>
      <UiButton variant="danger" class="shrink-0" @click="$emit('remover')">
        <Icon name="lucide:trash-2" class="size-4" aria-hidden="true" />
        <span class="sr-only sm:not-sr-only">Excluir</span>
        <span class="sr-only">o link {{ nome }}</span>
      </UiButton>
    </div>

    <AdminField :id="`${id}-url`" label="Link" :dica="dica" :erro="erroUrl" :falta="!url">
      <div class="flex gap-2">
        <UiInput
          :id="`${id}-url`"
          v-model="url"
          type="url"
          mono
          placeholder="https://…"
          :invalid="Boolean(erroUrl)"
          :describedby="descricao"
          class="min-w-0 flex-1" />
        <UiButton
          variant="secondary"
          :to="valida ? url : ''"
          external
          :disabled="!valida"
          class="shrink-0 font-medium">
          Testar
          <Icon name="lucide:arrow-up-right" class="size-3.5" aria-hidden="true" />
          <span class="sr-only">{{ nome }} (abre em nova aba)</span>
        </UiButton>
      </div>
    </AdminField>
  </div>
</template>
