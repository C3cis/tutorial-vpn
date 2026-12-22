<script setup lang="ts">
  defineProps({
    passos: { type: Array as PropType<Passo[]>, default: () => [] },
    atual: { type: Number, default: 0 },
  })

  const emit = defineEmits<(event: 'ir', indice: number) => void>()
</script>

<template>
  <UiCard as="nav" padding="sm" aria-labelledby="todos-os-passos" class="flex flex-col gap-1">
    <h2 id="todos-os-passos" class="m-0 pb-1.5 text-[15px] font-bold">Todos os passos</h2>
    <ol class="m-0 flex list-none flex-col gap-1 p-0">
      <li v-for="(passo, i) in passos" :key="passo.id">
        <button
          type="button"
          :aria-current="i === atual ? 'step' : undefined"
          :class="[
            'flex min-h-11 w-full cursor-pointer items-center gap-2.5 rounded-sm border-0 px-2 py-1 text-left text-[13px] transition-colors',
            i === atual
              ? 'bg-primary-50 font-semibold text-ink'
              : 'bg-transparent text-ink-2 hover:bg-soft-2',
          ]"
          @click="emit('ir', i)">
          <span
            :class="[
              'flex size-[22px] flex-none items-center justify-center rounded-full text-[11px] font-bold',
              i === atual
                ? 'bg-primary text-white'
                : i < atual
                  ? 'bg-ok-bg text-ok-fg'
                  : 'bg-soft text-ink-3',
            ]"
            aria-hidden="true">
            <Icon v-if="i < atual" name="lucide:check" class="size-3" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="flex-1">
            <span class="sr-only">Passo {{ i + 1 }}:</span>
            {{ passo.titulo }}
            <span v-if="i < atual" class="sr-only">(concluído)</span>
          </span>
          <UiTooltip v-if="passo.tipo === 'comando'" text="Tem comando de terminal">
            <span class="flex items-center text-ink-3">
              <Icon name="lucide:terminal" class="size-3.5" aria-hidden="true" />
              <span class="sr-only">(tem comando)</span>
            </span>
          </UiTooltip>
        </button>
      </li>
    </ol>
  </UiCard>
</template>
