<script setup lang="ts">
  defineProps({
    etapas: { type: Array as PropType<EtapaProgresso[]>, default: () => [] },
  })

  const emit = defineEmits<(event: 'ir', indice: number) => void>()

  const chip = {
    atual: 'bg-primary text-white hover:bg-primary-hover',
    concluida: 'bg-primary-50 text-primary-hover hover:bg-[#d6e3fb]',
    futura: 'bg-soft-2 text-ink-3 hover:bg-track hover:text-ink-2',
  } as const

  const bolinha = {
    atual: 'bg-white text-primary-hover',
    concluida: 'bg-primary text-white',
    futura: 'bg-white text-ink-3',
  } as const

  const leitura = { atual: 'etapa atual', concluida: 'concluída', futura: 'a fazer' } as const
</script>

<template>
  <ol aria-label="Etapas" class="m-0 flex list-none flex-wrap gap-2 p-0">
    <li v-for="(etapa, i) in etapas" :key="etapa.nome">
      <button
        type="button"
        :aria-current="etapa.estado === 'atual' ? 'step' : undefined"
        :class="[
          'flex min-h-11 cursor-pointer items-center gap-2 rounded-full border-0 py-[5px] pr-3 pl-[5px] text-[13px] font-semibold transition-colors sm:min-h-0',
          chip[etapa.estado],
        ]"
        @click="emit('ir', etapa.inicio)">
        <span
          :class="[
            'flex size-[22px] items-center justify-center rounded-full text-xs',
            bolinha[etapa.estado],
          ]"
          aria-hidden="true">
          <Icon v-if="etapa.estado === 'concluida'" name="lucide:check" class="size-3.5" />
          <template v-else>{{ i + 1 }}</template>
        </span>
        {{ etapa.nome }}
        <span class="sr-only">({{ leitura[etapa.estado] }}): ir para o primeiro passo</span>
      </button>
    </li>
  </ol>
</template>
