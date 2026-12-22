<script setup lang="ts">
  const props = defineProps({
    item: { type: Object as PropType<HistoricoItem>, required: true },
  })

  const acao = computed(() => acaoHistorico(props.item.acao))
  const mudancas = computed(() => props.item.diferenca ?? [])
  const aberto = ref(false)
</script>

<template>
  <li class="flex flex-col gap-3 py-4">
    <div class="flex flex-wrap items-start gap-3">
      <AppAvatar :usuario-id="item.usuario" size="sm" />
      <div class="flex min-w-0 flex-1 flex-col gap-1">
        <div class="flex flex-wrap items-center gap-2 text-sm">
          <span class="font-semibold">{{ item.usuario }}</span>
          <span
            :class="[
              'rounded-[4px] px-1.5 py-0.5 text-[11px] font-bold tracking-[0.04em]',
              acao.classe,
            ]">
            {{ acao.rotulo }}
          </span>
          <span class="font-mono text-xs text-ink-3">{{ item.alvo }}</span>
        </div>
        <p class="m-0 text-sm text-ink-2">{{ item.descricao }}</p>
      </div>
      <NuxtTime
        :datetime="item.criadoEm"
        locale="pt-BR"
        day="2-digit"
        month="2-digit"
        year="numeric"
        hour="2-digit"
        minute="2-digit"
        class="text-xs whitespace-nowrap text-ink-3" />
    </div>

    <CollapsibleRoot v-if="mudancas.length" v-model:open="aberto" class="ml-11">
      <CollapsibleTrigger
        class="flex min-h-11 cursor-pointer items-center gap-1.5 rounded-sm border-0 bg-transparent px-0 text-[13px] font-semibold text-primary hover:text-primary-hover sm:min-h-8">
        <Icon
          name="lucide:chevron-right"
          :class="['size-4 transition-transform', aberto ? 'rotate-90' : '']"
          aria-hidden="true" />
        {{ aberto ? 'Esconder' : 'Ver' }} {{ mudancas.length }}
        {{ mudancas.length === 1 ? 'alteração' : 'alterações' }}
      </CollapsibleTrigger>
      <CollapsibleContent class="mt-2 rounded-md border border-line bg-soft-2 px-3 py-1">
        <AdminHistoryDiff :mudancas="mudancas" />
      </CollapsibleContent>
    </CollapsibleRoot>
  </li>
</template>
