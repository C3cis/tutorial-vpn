<script setup lang="ts">
  const props = defineProps({
    comando: { type: Object as PropType<Comando>, required: true },
  })

  const leitura = computed(() => props.comando.etiqueta === 'LEITURA')
  const titulo = computed(() => (props.comando.prompt === '#' ? 'root@cbpf: ~' : 'usuario@cbpf: ~'))
</script>

<template>
  <div
    class="overflow-hidden rounded-lg border border-term-line bg-term-bg text-term-text shadow-term">
    <div class="flex items-center gap-2 border-b border-term-line bg-term-bar px-3.5 py-2.5">
      <span
        v-for="i in 3"
        :key="i"
        class="size-[11px] rounded-full bg-term-dot"
        aria-hidden="true" />
      <span class="ml-2 font-mono text-xs text-term-muted">{{ titulo }}</span>
      <span
        :class="[
          'ml-auto rounded-[5px] px-2 py-[3px] text-[11px] font-bold',
          leitura ? 'bg-read-bg-dark text-read-fg-dark' : 'bg-alter-bg-dark text-alter-fg-dark',
        ]">
        {{ comando.etiqueta }}
      </span>
    </div>

    <div class="flex flex-col gap-3.5 p-4 sm:flex-row sm:items-start sm:p-[22px]">
      <code
        class="min-w-0 flex-1 font-mono text-[15px] leading-[1.7] break-all whitespace-pre-wrap sm:text-base">
        <span class="mr-[1ch] text-term-prompt select-none">{{ comando.prompt }}</span
        >{{ comando.texto
        }}<span
          class="ml-1 inline-block h-[18px] w-[9px] bg-term-accent align-[-3px]"
          aria-hidden="true" />
      </code>
      <TutorialCopyButton :texto="comando.texto" class="self-end sm:self-auto" />
    </div>

    <div
      v-if="comando.partes.length"
      class="flex flex-col gap-2.5 border-t border-term-line px-4 py-4 sm:px-[22px]">
      <span class="text-[11px] font-bold tracking-[0.08em] text-term-muted">
        O QUE CADA PARTE FAZ · {{ leitura ? 'SÓ CONSULTA' : 'MUDA O SISTEMA' }}
      </span>
      <dl
        class="m-0 grid grid-cols-1 gap-x-5 gap-y-1 text-sm sm:grid-cols-[minmax(120px,max-content)_1fr] sm:gap-y-2">
        <template v-for="parte in comando.partes" :key="parte.trecho">
          <dt class="font-mono text-[13px] break-all text-term-accent">{{ parte.trecho }}</dt>
          <dd class="m-0 mb-2 text-on-navy sm:mb-0">{{ parte.significado }}</dd>
        </template>
      </dl>
    </div>
  </div>
</template>
