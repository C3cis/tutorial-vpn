<script setup lang="ts">
  defineProps({
    passos: { type: Array as PropType<PassoEditor[]>, default: () => [] },
    atual: { type: String, default: '' },
    nome: { type: String, required: true },
    novo: { type: Boolean, default: false },
  })

  const emit = defineEmits<{
    (event: 'selecionar', id: string): void
    (event: 'mover', id: string, delta: number): void
    (event: 'adicionar'): void
  }>()
</script>

<template>
  <UiCard as="nav" padding="sm" aria-labelledby="lista-passos" class="flex flex-col gap-1">
    <h2 id="lista-passos" class="m-0 px-1.5 pt-0.5 pb-2 text-sm font-bold">Passos do {{ nome }}</h2>

    <ol class="m-0 flex list-none flex-col gap-1 p-0">
      <li
        v-for="(passo, i) in passos"
        :key="passo.id"
        :class="[
          'flex items-center gap-1 rounded-md pr-1',
          passo.id === atual ? 'bg-primary-50' : 'hover:bg-soft-2',
        ]">
        <button
          type="button"
          :aria-current="passo.id === atual ? 'step' : undefined"
          :class="[
            'flex min-h-11 min-w-0 flex-1 cursor-pointer items-center gap-2 border-0 bg-transparent py-1 pl-2 text-left text-[13px] text-ink',
            passo.id === atual ? 'font-semibold' : '',
          ]"
          @click="emit('selecionar', passo.id)">
          <span
            :class="[
              'flex size-[22px] flex-none items-center justify-center rounded-full text-[11px] font-bold',
              passo.id === atual ? 'bg-primary text-white' : 'bg-soft text-ink-3',
            ]"
            aria-hidden="true">
            <Icon v-if="passo.tipo === 'comando'" name="lucide:terminal" class="size-3" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="truncate">
            <span class="sr-only"
              >Passo {{ i + 1 }}{{ passo.tipo === 'comando' ? ', comando' : '' }}:</span
            >
            {{ passo.titulo }}
          </span>
        </button>
        <UiTooltip text="Mover para cima">
          <button
            type="button"
            :disabled="i === 0"
            :aria-label="`Mover “${passo.titulo}” para cima`"
            class="grid size-11 shrink-0 cursor-pointer place-content-center rounded-sm border-0 bg-transparent text-ink-3 hover:bg-surface hover:text-ink disabled:cursor-not-allowed disabled:opacity-30 sm:size-8"
            @click="emit('mover', passo.id, -1)">
            <Icon name="lucide:arrow-up" class="size-4" aria-hidden="true" />
          </button>
        </UiTooltip>
        <UiTooltip text="Mover para baixo">
          <button
            type="button"
            :disabled="i === passos.length - 1"
            :aria-label="`Mover “${passo.titulo}” para baixo`"
            class="grid size-11 shrink-0 cursor-pointer place-content-center rounded-sm border-0 bg-transparent text-ink-3 hover:bg-surface hover:text-ink disabled:cursor-not-allowed disabled:opacity-30 sm:size-8"
            @click="emit('mover', passo.id, 1)">
            <Icon name="lucide:arrow-down" class="size-4" aria-hidden="true" />
          </button>
        </UiTooltip>
      </li>
      <li
        v-if="novo"
        class="flex min-h-11 items-center gap-2 rounded-md bg-primary-50 px-2 text-[13px] font-semibold">
        <span
          class="flex size-[22px] items-center justify-center rounded-full bg-primary text-[11px] font-bold text-white"
          aria-hidden="true">
          {{ passos.length + 1 }}
        </span>
        Novo passo (não salvo)
      </li>
    </ol>

    <button
      type="button"
      :disabled="novo"
      class="mt-1.5 flex min-h-11 cursor-pointer items-center justify-center gap-1.5 rounded-md border border-dashed border-line-strong bg-soft-2 text-[13px] font-semibold text-primary hover:border-primary disabled:cursor-not-allowed disabled:opacity-45"
      @click="emit('adicionar')">
      <Icon name="lucide:plus" class="size-4" aria-hidden="true" />
      Adicionar passo
    </button>
  </UiCard>
</template>
