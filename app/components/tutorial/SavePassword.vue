<script setup lang="ts">
  defineProps({
    conteudo: { type: Object as PropType<SalvarSenha>, required: true },
  })
</script>

<template>
  <UiCard
    id="salvar-senha"
    as="section"
    padding="sm"
    aria-labelledby="salvar-senha-titulo"
    class="flex flex-col gap-3">
    <div class="flex flex-col gap-1">
      <h2 id="salvar-senha-titulo" class="m-0 text-base font-semibold text-ink-2">
        {{ conteudo.titulo }}
      </h2>
      <TutorialRichText
        :texto="conteudo.texto"
        class="m-0 text-[13px] leading-relaxed text-ink-3" />
      <p v-if="conteudo.aviso" class="m-0 flex gap-1.5 text-xs leading-normal text-warn-fg">
        <Icon name="lucide:shield-alert" class="mt-px size-3.5 shrink-0" aria-hidden="true" />
        {{ conteudo.aviso }}
      </p>
    </div>
    <ol class="m-0 grid list-none grid-cols-1 gap-3 p-0 sm:grid-cols-2 lg:grid-cols-4">
      <li
        v-for="(passo, i) in conteudo.passos"
        :key="passo.imagem"
        class="flex flex-col gap-2 rounded-md border border-line bg-soft-2 p-2.5">
        <div class="flex gap-2 text-[13px] leading-normal text-ink-2">
          <span
            class="flex size-5 flex-none items-center justify-center rounded-full bg-soft text-[11px] font-bold text-ink-2"
            aria-hidden="true">
            {{ i + 1 }}
          </span>
          <TutorialRichText :texto="passo.texto" as="span" />
        </div>
        <img
          :src="comBase(passo.imagem)"
          :alt="`Captura de tela do passo ${i + 1} para salvar a senha`"
          loading="lazy"
          decoding="async"
          class="mx-auto mt-auto block h-auto max-h-44 w-auto max-w-full rounded-sm" />
      </li>
    </ol>
    <p v-if="conteudo.rodape" class="m-0 text-xs text-ink-3">{{ conteudo.rodape }}</p>
  </UiCard>
</template>
