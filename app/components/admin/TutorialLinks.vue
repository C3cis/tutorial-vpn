<script setup lang="ts">
  const route = useRoute()

  const { data: sistemas } = await useApi<SistemaResumo[]>('/admin/sistemas', {
    default: () => [],
  })

  // Voltando da edição de um sistema, abre o tutorial na mesma distribuição.
  function destino(chave: string): { path: string; query: Record<string, string> } {
    const { sistema, variante } = route.query

    return typeof variante === 'string' && variante && sistema === chave
      ? { path: '/', query: { so: chave, distro: variante } }
      : { path: '/', query: { so: chave } }
  }
</script>

<template>
  <nav
    aria-label="Tutorial por sistema"
    class="-mx-4 flex [scrollbar-width:none] gap-1 overflow-x-auto px-4 sm:mx-0 sm:px-0">
    <NuxtLink
      v-for="sistema in sistemas"
      :key="sistema.chave"
      :to="destino(sistema.chave)"
      class="flex min-h-11 shrink-0 items-center gap-2 rounded-t-md px-4 text-sm font-semibold whitespace-nowrap text-on-navy no-underline transition-colors hover:bg-navy-2 hover:text-white focus-visible:outline-white">
      <Icon :name="iconeSistema(sistema.chave)" class="size-4" aria-hidden="true" />
      {{ sistema.nome }}
    </NuxtLink>
  </nav>
</template>
