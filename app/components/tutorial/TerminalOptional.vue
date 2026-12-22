<script setup lang="ts">
  defineProps({
    variante: { type: Object as PropType<Variante>, required: true },
  })
</script>

<template>
  <UiCard as="section" padding="lg" aria-labelledby="opcional-terminal" class="flex flex-col gap-5">
    <div class="flex flex-col gap-1.5">
      <h2 id="opcional-terminal" class="m-0 text-xl font-bold">{{ variante.titulo }}</h2>
      <TutorialRichText
        :texto="variante.texto"
        class="m-0 text-[15px] leading-relaxed text-ink-2" />
    </div>
    <ol class="m-0 flex list-none flex-col gap-6 p-0">
      <li v-for="(passo, i) in variante.passos" :key="passo.id" class="flex flex-col gap-3">
        <div class="flex items-start gap-3">
          <span
            class="flex size-8 flex-none items-center justify-center rounded-md bg-primary-50 text-sm font-bold text-primary-hover"
            aria-hidden="true">
            {{ i + 1 }}
          </span>
          <div class="flex flex-col gap-1">
            <h3 class="m-0 text-base font-bold">{{ passo.titulo }}</h3>
            <TutorialRichText
              v-if="passo.texto"
              :texto="passo.texto"
              class="m-0 text-sm leading-relaxed text-ink-2" />
          </div>
        </div>
        <TutorialTerminalWindow v-if="passo.comando" :comando="passo.comando" />
      </li>
    </ol>
  </UiCard>
</template>
