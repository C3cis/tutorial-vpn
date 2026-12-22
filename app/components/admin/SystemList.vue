<script setup lang="ts">
  defineProps({
    sistemas: { type: Array as PropType<SistemaResumo[]>, default: () => [] },
  })

  const model = defineModel<string>({ required: true })

  function escolher(valor: unknown): void {
    if (typeof valor === 'string' && valor) model.value = valor
  }
</script>

<template>
  <nav aria-labelledby="sistemas-titulo" class="flex flex-col gap-2">
    <h2
      id="sistemas-titulo"
      class="m-0 px-1 pb-1 text-xs font-bold tracking-[0.08em] text-ink-3 uppercase">
      Sistemas
    </h2>
    <ToggleGroupRoot
      :model-value="model"
      type="single"
      orientation="vertical"
      aria-labelledby="sistemas-titulo"
      class="flex flex-col gap-2"
      @update:model-value="escolher">
      <ToggleGroupItem
        v-for="s in sistemas"
        :key="s.chave"
        :value="s.chave"
        :aria-pressed="s.chave === model"
        class="flex min-h-14 w-full cursor-pointer items-center gap-3 rounded-lg border border-line bg-surface px-3.5 py-2.5 text-left text-ink transition-colors hover:border-line-strong data-[state=on]:border-primary data-[state=on]:bg-primary-50">
        <Icon :name="iconeSistema(s.chave)" class="size-5 shrink-0 text-ink-2" aria-hidden="true" />
        <span class="flex flex-1 flex-col gap-0.5">
          <span class="text-sm font-semibold">{{ s.nome }}</span>
          <span class="text-xs text-ink-3">
            {{
              s.faltando === 0
                ? 'Tudo preenchido'
                : `${s.faltando} ${s.faltando === 1 ? 'item faltando' : 'itens faltando'}`
            }}
            <template v-if="s.pendente"> · rascunho</template>
          </span>
        </span>
        <span
          :class="['size-2.5 shrink-0 rounded-full', s.faltando === 0 ? 'bg-ok' : 'bg-warn']"
          aria-hidden="true" />
      </ToggleGroupItem>
    </ToggleGroupRoot>
    <div class="flex gap-3.5 px-1 py-1.5 text-xs text-ink-3">
      <span class="flex items-center gap-1.5">
        <span class="size-2 rounded-full bg-ok" aria-hidden="true" />
        Completo
      </span>
      <span class="flex items-center gap-1.5">
        <span class="size-2 rounded-full bg-warn" aria-hidden="true" />
        Falta algo
      </span>
    </div>
  </nav>
</template>
