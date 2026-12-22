<script setup lang="ts">
  defineProps({
    id: { type: String, required: true },
    label: { type: String, required: true },
  })

  const model = defineModel<boolean>({ default: false })
</script>

<template>
  <div class="flex items-start gap-2.5">
    <CheckboxRoot
      :id="id"
      v-model="model"
      :aria-label="label"
      class="mt-0.5 grid size-5 shrink-0 cursor-pointer place-content-center rounded-[5px] border border-line-strong bg-surface data-[state=checked]:border-primary data-[state=checked]:bg-primary">
      <CheckboxIndicator class="text-white">
        <Icon name="lucide:check" class="size-3.5" aria-hidden="true" />
      </CheckboxIndicator>
    </CheckboxRoot>
    <UiLabel :for="id" class="cursor-pointer text-sm font-normal text-ink-2">
      {{ label }}
    </UiLabel>
  </div>
</template>
