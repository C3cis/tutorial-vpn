<script setup lang="ts">
  import { TabsList as RekaTabsList } from 'reka-ui'

  defineProps({
    items: { type: Array as PropType<UiOpcao[]>, default: () => [] },
    label: { type: String, required: true },
  })

  const lista = useTemplateRef<{ $el: HTMLElement }>('lista')

  // No celular as abas rolam para o lado: a aba aberta precisa ficar visível.
  // Só rola a faixa de abas para o lado; a página fica onde está.
  function mostrarAtiva(): void {
    const faixa = lista.value?.$el
    const ativa = faixa?.querySelector<HTMLElement>('[data-state="active"]')

    if (!faixa || !ativa) return

    const inicio = ativa.getBoundingClientRect().left - faixa.getBoundingClientRect().left

    faixa.scrollLeft += inicio - (faixa.clientWidth - ativa.offsetWidth) / 2
  }

  onMounted(mostrarAtiva)
  onUpdated(mostrarAtiva)
</script>

<template>
  <RekaTabsList
    ref="lista"
    :aria-label="label"
    class="-mx-4 flex [scrollbar-width:none] gap-1 overflow-x-auto px-4 sm:mx-0 sm:px-0">
    <TabsTrigger
      v-for="item in items"
      :key="item.value"
      :value="item.value"
      class="flex min-h-11 shrink-0 cursor-pointer items-center gap-2 rounded-t-md px-4 text-sm font-semibold whitespace-nowrap text-on-navy transition-colors hover:bg-navy-2 hover:text-white focus-visible:outline-white data-[state=active]:bg-page data-[state=active]:text-navy">
      <Icon v-if="item.icon" :name="item.icon" class="size-4" aria-hidden="true" />
      {{ item.label }}
    </TabsTrigger>
  </RekaTabsList>
</template>
