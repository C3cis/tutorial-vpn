<script setup lang="ts">
  defineProps({
    mudancas: { type: Array as PropType<MudancaHistorico[]>, default: () => [] },
  })

  function objeto(valor: unknown): boolean {
    return typeof valor === 'object' && valor !== null
  }

  function antes(m: MudancaHistorico): string {
    return (m.antes === null || m.antes === undefined) && objeto(m.depois)
      ? '(não existia)'
      : valorHistorico(m.antes)
  }

  function depois(m: MudancaHistorico): string {
    return (m.depois === null || m.depois === undefined) && objeto(m.antes)
      ? '(removido)'
      : valorHistorico(m.depois)
  }
</script>

<template>
  <ul class="m-0 flex list-none flex-col p-0">
    <li
      v-for="m in mudancas"
      :key="m.campo"
      class="flex flex-col gap-1.5 border-b border-divider py-2.5 last:border-0">
      <span class="text-[13px] font-semibold text-ink">{{ campoHistorico(m.campo) }}</span>
      <div class="grid gap-1.5 text-[13px] leading-relaxed sm:grid-cols-2 sm:gap-3">
        <p
          class="m-0 rounded-md bg-[#fdf3f2] px-2.5 py-1.5 break-words whitespace-pre-line text-danger-fg">
          <span class="sr-only">Antes:</span>
          <span class="mr-1 text-[11px] font-bold tracking-[0.04em] uppercase" aria-hidden="true">
            Antes
          </span>
          <span class="line-clamp-6">{{ antes(m) }}</span>
        </p>
        <p class="m-0 rounded-md bg-ok-bg px-2.5 py-1.5 break-words whitespace-pre-line text-ok-fg">
          <span class="sr-only">Depois:</span>
          <span class="mr-1 text-[11px] font-bold tracking-[0.04em] uppercase" aria-hidden="true">
            Depois
          </span>
          <span class="line-clamp-6">{{ depois(m) }}</span>
        </p>
      </div>
    </li>
  </ul>
</template>
