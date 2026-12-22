<script setup lang="ts">
  const props = defineProps({
    erros: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
  })

  const partes = defineModel<ParteComando[]>({ required: true })

  function erroParte(i: number): string {
    return props.erros[`comando.partes.${i}`] ?? ''
  }

  function adicionar(): void {
    partes.value.push({ trecho: '', significado: '' })
  }

  function remover(i: number): void {
    partes.value.splice(i, 1)
  }
</script>

<template>
  <fieldset class="m-0 flex flex-col gap-2 border-0 p-0">
    <legend class="mb-2 p-0 text-[13px] font-semibold">O que cada parte faz</legend>
    <div v-for="(parte, i) in partes" :key="i" class="flex flex-col gap-1">
      <div class="flex gap-2">
        <label :for="`parte-trecho-${i}`" class="sr-only">Trecho {{ i + 1 }}</label>
        <UiInput
          :id="`parte-trecho-${i}`"
          v-model="parte.trecho"
          mono
          placeholder="trecho"
          :invalid="Boolean(erroParte(i))"
          class="flex-[0_1_200px]" />
        <label :for="`parte-significado-${i}`" class="sr-only"
          >Significado do trecho {{ i + 1 }}</label
        >
        <UiInput
          :id="`parte-significado-${i}`"
          v-model="parte.significado"
          placeholder="o que faz"
          :invalid="Boolean(erroParte(i))"
          class="min-w-0 flex-1" />
        <UiTooltip text="Remover parte">
          <button
            type="button"
            :aria-label="`Remover a parte ${i + 1}`"
            class="grid size-11 shrink-0 cursor-pointer place-content-center rounded-md border border-line-strong bg-surface text-ink-3 hover:text-danger-fg"
            @click="remover(i)">
            <Icon name="lucide:x" class="size-4" aria-hidden="true" />
          </button>
        </UiTooltip>
      </div>
      <p v-if="erroParte(i)" class="m-0 text-xs font-medium text-danger-fg" role="alert">
        {{ erroParte(i) }}
      </p>
    </div>
    <button
      type="button"
      class="flex min-h-11 cursor-pointer items-center gap-1.5 self-start rounded-md border border-dashed border-line-strong bg-surface px-3 text-[13px] font-semibold text-primary hover:border-primary sm:min-h-9"
      @click="adicionar">
      <Icon name="lucide:plus" class="size-4" aria-hidden="true" />
      Adicionar parte
    </button>
  </fieldset>
</template>
