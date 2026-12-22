<script setup lang="ts">
  defineProps({
    id: { type: String, required: true },
    items: { type: Array as PropType<UiOpcao[]>, default: () => [] },
    placeholder: { type: String, default: 'Selecione' },
  })

  const model = defineModel<string>({ default: '' })
</script>

<template>
  <SelectRoot v-model="model">
    <SelectTrigger
      :id="id"
      class="flex min-h-11 w-full cursor-pointer items-center justify-between gap-2 rounded-md border border-line-strong bg-surface px-3 text-left text-sm text-ink data-placeholder:text-ink-3">
      <SelectValue :placeholder="placeholder" />
      <Icon name="lucide:chevron-down" class="size-4 text-ink-3" aria-hidden="true" />
    </SelectTrigger>
    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="4"
        class="z-50 max-h-72 min-w-(--reka-select-trigger-width) overflow-hidden rounded-md border border-line bg-surface shadow-lg">
        <SelectViewport class="p-1">
          <SelectItem
            v-for="item in items"
            :key="item.value"
            :value="item.value"
            class="flex min-h-10 cursor-pointer items-center justify-between gap-2 rounded-sm px-2.5 text-sm text-ink outline-none data-disabled:opacity-45 data-highlighted:bg-primary-50">
            <SelectItemText>{{ item.label }}</SelectItemText>
            <SelectItemIndicator>
              <Icon name="lucide:check" class="size-4 text-primary" aria-hidden="true" />
            </SelectItemIndicator>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
