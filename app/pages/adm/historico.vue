<script setup lang="ts">
  definePageMeta({ layout: 'admin' })

  useSeoMeta({ title: 'Histórico · Administração' })

  const { data: itens, refresh } = await useApi<HistoricoItem[]>('/admin/historico', {
    query: { limite: 100 },
    default: () => [],
  })
</script>

<template>
  <div class="mx-auto flex max-w-4xl flex-col gap-4">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div class="flex flex-col gap-1">
        <h1 class="m-0 text-[26px] font-bold">Histórico</h1>
        <p class="m-0 text-sm text-ink-3">
          Quem salvou, publicou ou alterou o tutorial, e quando. Mostra as 100 ações mais recentes.
        </p>
      </div>
      <UiButton variant="secondary" @click="refresh()">
        <Icon name="lucide:refresh-cw" class="size-4" aria-hidden="true" />
        Atualizar
      </UiButton>
    </div>

    <UiCard padding="md">
      <ol v-if="itens.length" class="m-0 list-none divide-y divide-line p-0">
        <AdminHistoryItem v-for="item in itens" :key="item.id" :item="item" />
      </ol>
      <p v-else class="m-0 py-6 text-center text-sm text-ink-3">Nenhuma ação registrada ainda.</p>
    </UiCard>
  </div>
</template>
