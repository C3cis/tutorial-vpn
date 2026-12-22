<script setup lang="ts">
  defineProps({
    erros: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
  })

  const model = defineModel<PassoSchema>({ required: true })

  const segunda = ref(Boolean(model.value.imagemExtra))
</script>

<template>
  <div class="flex flex-col gap-3.5">
    <div class="flex flex-wrap items-start gap-4">
      <div class="flex min-w-0 flex-[999_1_260px] flex-col gap-3.5">
        <AdminFileUpload id="passo-imagem-arquivo" v-model="model.imagem" tipo="imagem" />
        <AdminField
          v-if="!arquivoEnviado(model.imagem)"
          id="passo-imagem"
          label="Endereço da captura"
          dica="Ou cole um endereço https:// (assets do CBPF)"
          :erro="erros.imagem">
          <UiInput
            id="passo-imagem"
            v-model="model.imagem"
            mono
            placeholder="https://assets.example.com/…"
            :invalid="Boolean(erros.imagem)" />
        </AdminField>
        <AdminField
          id="passo-imagem-alt"
          label="Texto alternativo"
          dica="O que a imagem mostra, para quem usa leitor de tela"
          :erro="erros.imagemAlt">
          <UiInput
            id="passo-imagem-alt"
            v-model="model.imagemAlt"
            :invalid="Boolean(erros.imagemAlt)" />
        </AdminField>
      </div>
      <div
        class="grid aspect-[4/3] flex-[1_1_140px] place-items-center overflow-hidden rounded-md border border-line bg-soft-2">
        <img
          v-if="model.imagem && enderecoDeImagem(model.imagem)"
          :src="comBase(model.imagem)"
          alt=""
          class="max-h-full max-w-full object-contain" />
        <Icon v-else name="lucide:image" class="size-6 text-ink-3" aria-hidden="true" />
      </div>
    </div>

    <AdminField id="passo-legenda" label="Legenda (opcional)">
      <UiInput id="passo-legenda" v-model="model.legendaImagem" />
    </AdminField>

    <UiCheckbox id="passo-segunda" v-model="segunda" label="Este passo tem uma segunda imagem" />

    <div v-if="segunda" class="flex flex-col gap-3.5">
      <AdminFileUpload id="passo-imagem-extra-arquivo" v-model="model.imagemExtra" tipo="imagem" />
      <div class="flex flex-wrap gap-4">
        <AdminField
          v-if="!arquivoEnviado(model.imagemExtra)"
          id="passo-imagem-extra"
          label="Endereço da segunda imagem"
          :erro="erros.imagemExtra"
          class="flex-[1_1_220px]">
          <UiInput
            id="passo-imagem-extra"
            v-model="model.imagemExtra"
            mono
            placeholder="https://assets.example.com/…" />
        </AdminField>
        <AdminField
          id="passo-imagem-extra-alt"
          label="Texto alternativo da segunda imagem"
          :erro="erros.imagemExtraAlt"
          class="flex-[1_1_220px]">
          <UiInput id="passo-imagem-extra-alt" v-model="model.imagemExtraAlt" />
        </AdminField>
      </div>
    </div>
  </div>
</template>
