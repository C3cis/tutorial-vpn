<script setup lang="ts">
  const props = defineProps({
    sistema: { type: Object as PropType<Sistema>, required: true },
    variantes: { type: Array as PropType<Variante[]>, default: () => [] },
    etapas: { type: Array as PropType<EtapaProgresso[]>, default: () => [] },
    progresso: { type: Number, default: 0 },
    aviso: { type: String, default: '' },
  })

  const variante = defineModel<string>('variante', { default: '' })

  const emit = defineEmits<(event: 'ir', indice: number) => void>()

  const opcoes = computed<UiOpcao[]>(() =>
    props.variantes.map((v) => ({
      value: v.chave,
      label: v.rotulo,
      marcas: marcasVariante(v.chave),
    })),
  )
  const links = computed(() => props.sistema.links.filter((l) => l.url))
</script>

<template>
  <UiCard class="flex flex-col gap-3.5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl leading-tight font-bold sm:text-[22px]">
        VPN no {{ sistema.nome }}
        <span class="mt-1 block text-sm font-normal text-ink-3 sm:mt-0 sm:inline">
          <span class="hidden sm:inline">· </span>{{ sistema.requisito }}
        </span>
      </h1>
      <UiToggleGroup
        v-if="opcoes.length > 1"
        v-model="variante"
        :items="opcoes"
        label="Distribuição" />
    </div>

    <TutorialRichText
      v-if="sistema.introducao"
      :texto="sistema.introducao"
      class="m-0 text-sm leading-relaxed text-ink-2" />

    <p
      v-if="aviso"
      class="m-0 flex gap-2 rounded-md bg-warn-bg px-3 py-2.5 text-[13px] leading-normal text-warn-fg">
      <Icon name="lucide:triangle-alert" class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <TutorialRichText :texto="aviso" as="span" />
    </p>

    <TutorialPhaseChips :etapas="etapas" @ir="(i) => emit('ir', i)" />
    <UiProgress :value="progresso" :label="`Progresso no tutorial do ${sistema.nome}`" />

    <div
      v-if="links.length"
      class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-primary/25 bg-primary-50 p-4">
      <div class="flex items-start gap-3">
        <span
          class="grid size-10 shrink-0 place-content-center rounded-md bg-primary text-white"
          aria-hidden="true">
          <Icon name="lucide:download" class="size-5" />
        </span>
        <div class="flex flex-col gap-0.5">
          <p class="m-0 text-[15px] font-bold text-ink">Links para a instalação</p>
          <p class="m-0 text-[13px] text-ink-2">
            Acompanhe os links abaixo para baixar e instalar o que o passo a passo pede.
          </p>
        </div>
      </div>
      <div class="flex flex-wrap gap-2">
        <UiButton
          v-for="link in links"
          :key="link.chave"
          :to="link.url"
          variant="claro"
          external
          class="w-full text-center sm:w-auto sm:whitespace-nowrap">
          {{ link.rotulo }}
          <Icon name="lucide:arrow-up-right" class="size-4" aria-hidden="true" />
          <span class="sr-only">(abre em nova aba)</span>
        </UiButton>
      </div>
    </div>

    <p v-else-if="sistema.versaoConferida" class="m-0 text-[13px] text-ink-3">
      {{ sistema.app }} · {{ sistema.versaoConferida }}
      <template v-if="sistema.dataVersao">
        · conferido em
        <NuxtTime :datetime="sistema.dataVersao" locale="pt-BR" time-zone="UTC" />
      </template>
    </p>
  </UiCard>
</template>
