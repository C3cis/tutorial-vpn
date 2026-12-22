<script setup lang="ts">
  defineProps({
    items: { type: Array as PropType<UiOpcao[]>, default: () => [] },
    label: { type: String, required: true },
  })

  const model = defineModel<string>({ required: true })

  function escolher(valor: unknown): void {
    if (typeof valor === 'string' && valor) model.value = valor
  }
</script>

<template>
  <ToggleGroupRoot
    :model-value="model"
    type="single"
    :aria-label="label"
    class="inline-flex flex-wrap gap-1 rounded-[10px] bg-soft p-1"
    @update:model-value="escolher">
    <ToggleGroupItem
      v-for="item in items"
      :key="item.value"
      :value="item.value"
      :aria-pressed="item.value === model"
      class="flex min-h-11 cursor-pointer items-center gap-2 rounded-[7px] px-3 text-[13px] text-ink-2 transition-colors hover:text-ink data-[state=on]:bg-surface data-[state=on]:font-semibold data-[state=on]:text-ink data-[state=on]:shadow-segment sm:min-h-[34px]">
      <Icon v-if="item.icon" :name="item.icon" class="size-4" aria-hidden="true" />
      <span v-if="item.marcas?.length" class="flex items-center gap-1" aria-hidden="true">
        <Icon v-for="m in item.marcas" :key="m.icon" :name="m.icon" :class="['size-4', m.cor]" />
      </span>
      {{ item.label }}
    </ToggleGroupItem>
  </ToggleGroupRoot>
</template>
