<script setup lang="ts">
  defineProps({
    items: { type: Array as PropType<UiAccordionItem[]>, default: () => [] },
  })
</script>

<template>
  <AccordionRoot type="single" collapsible class="flex flex-col divide-y divide-line">
    <AccordionItem v-for="item in items" :key="item.value" :value="item.value">
      <AccordionHeader as="h3" class="m-0">
        <AccordionTrigger
          class="group flex min-h-12 w-full cursor-pointer items-center justify-between gap-4 py-3 text-left text-[15px] font-semibold text-ink">
          {{ item.titulo }}
          <Icon
            name="lucide:chevron-down"
            class="size-4 shrink-0 text-ink-3 transition-transform group-data-[state=open]:rotate-180"
            aria-hidden="true" />
        </AccordionTrigger>
      </AccordionHeader>
      <AccordionContent class="overflow-hidden pb-4 text-[15px] leading-relaxed text-ink-2">
        <slot name="conteudo" :item="item" />
      </AccordionContent>
    </AccordionItem>
  </AccordionRoot>
</template>
