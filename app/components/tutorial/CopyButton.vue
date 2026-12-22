<script setup lang="ts">
  const props = defineProps({
    texto: { type: String, required: true },
  })

  const copiado = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined

  async function copiar(): Promise<void> {
    try {
      await navigator.clipboard.writeText(props.texto)
    } catch {
      useToast.toast({ titulo: 'Não foi possível copiar', tipo: 'error' })

      return
    }

    copiado.value = true
    clearTimeout(timer)
    timer = setTimeout(() => {
      copiado.value = false
    }, 2000)
  }

  watch(
    () => props.texto,
    () => {
      copiado.value = false
    },
  )

  onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <button
    type="button"
    class="flex min-h-11 shrink-0 cursor-pointer items-center gap-1.5 rounded-sm border-0 bg-primary px-3.5 text-[13px] font-semibold text-white transition-colors hover:bg-primary-hover focus-visible:outline-term-accent sm:min-h-9"
    @click="copiar">
    <Icon :name="copiado ? 'lucide:check' : 'lucide:copy'" class="size-3.5" aria-hidden="true" />
    <span aria-live="polite">{{ copiado ? 'Copiado' : 'Copiar' }}</span>
  </button>
</template>
