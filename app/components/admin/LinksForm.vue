<script setup lang="ts">
  const props = defineProps({
    links: { type: Array as PropType<LinkSistema[]>, default: () => [] },
    erros: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
  })

  const model = defineModel<SistemaSchema>({ required: true })

  const maximo = 10

  function dica(chave: string): string {
    return props.links.find((l) => l.chave === chave)?.dica ?? ''
  }

  function adicionar(): void {
    model.value.links.push({ chave: '', rotulo: '', url: '' })
  }

  function remover(i: number): void {
    model.value.links.splice(i, 1)
  }
</script>

<template>
  <UiCard as="section" padding="lg" class="flex flex-col gap-4" aria-labelledby="instalacao">
    <div class="flex flex-col gap-1">
      <AdminSectionTitle id="instalacao" icone="lucide:download" titulo="Instalação" />
      <p class="m-0 text-[13px] text-ink-3">
        Cada link vira um botão no tutorial, na ordem desta lista.
      </p>
    </div>

    <AdminLinkField
      v-for="(link, i) in model.links"
      :key="link.chave || `novo-${i}`"
      v-model:rotulo="link.rotulo"
      v-model:url="link.url"
      :indice="i"
      :dica="dica(link.chave)"
      :erro-rotulo="erros[`links.${i}.rotulo`]"
      :erro-url="erros[`links.${i}.url`]"
      @remover="remover(i)" />

    <p v-if="!model.links.length" class="m-0 text-[13px] text-ink-3">
      Nenhum link: o tutorial deste sistema fica sem botão de download.
    </p>

    <UiButton
      variant="secondary"
      class="self-start"
      :disabled="model.links.length >= maximo"
      @click="adicionar">
      <Icon name="lucide:plus" class="size-4" aria-hidden="true" />
      Adicionar link
    </UiButton>

    <div class="flex flex-wrap gap-4">
      <AdminField
        id="versao-conferida"
        label="Versão conferida do app"
        :erro="erros.versaoConferida"
        class="flex-[1_1_180px]">
        <UiInput id="versao-conferida" v-model="model.versaoConferida" mono />
      </AdminField>
      <AdminField
        id="conferido-em"
        label="Conferido em"
        :erro="erros.conferidoEm"
        class="flex-[1_1_180px]">
        <UiInput id="conferido-em" v-model="model.conferidoEm" type="date" />
      </AdminField>
    </div>
  </UiCard>
</template>
