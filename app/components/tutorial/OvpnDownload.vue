<script setup lang="ts">
  const { data: ovpn } = await useOvpn()
  const { proxy } = useScriptUmamiAnalytics()

  const externo = computed(() => Boolean(ovpn.value?.url.startsWith('https://')))
</script>

<template>
  <section
    aria-labelledby="ovpn-titulo"
    class="flex flex-wrap items-center justify-between gap-4 rounded-lg border px-4 py-4 sm:px-[22px] sm:py-[18px]"
    :class="ovpn ? 'border-primary/30 bg-primary-50' : 'border-line bg-surface'">
    <div class="flex min-w-0 items-start gap-3.5 sm:items-center">
      <span
        class="grid size-11 shrink-0 place-content-center rounded-md"
        :class="ovpn ? 'bg-primary text-white' : 'bg-soft text-ink-3'"
        aria-hidden="true">
        <Icon name="lucide:file-key-2" class="size-5" />
      </span>
      <div class="flex min-w-0 flex-col gap-0.5">
        <h2 id="ovpn-titulo" class="m-0 text-[15px] font-bold text-ink">
          Arquivo de configuração da VPN do CBPF (.ovpn)
        </h2>
        <p class="m-0 text-[13px] leading-relaxed text-ink-2">
          Baixe e guarde este arquivo: ele é importado no aplicativo durante o passo a passo.
        </p>
        <p v-if="ovpn" class="m-0 text-xs text-ink-3">
          <span class="font-semibold text-ink-2">{{ ovpn.nome }}</span>
          · atualizado em
          <NuxtTime
            :datetime="ovpn.enviadoEm"
            locale="pt-BR"
            day="2-digit"
            month="2-digit"
            year="numeric" />
        </p>
      </div>
    </div>

    <a
      v-if="ovpn"
      :href="comBase(ovpn.url)"
      :download="externo ? undefined : ovpn.nome"
      :target="externo ? '_blank' : undefined"
      :rel="externo ? 'noopener noreferrer' : undefined"
      class="inline-flex min-h-11 items-center justify-center gap-2 rounded-md border border-transparent bg-primary px-5 text-sm font-semibold whitespace-nowrap text-white no-underline transition-colors hover:bg-primary-hover hover:text-white"
      @click="proxy.track('baixar ovpn', {})">
      <Icon name="lucide:download" class="size-4" aria-hidden="true" />
      Baixar arquivo .ovpn
      <span v-if="externo" class="sr-only">(abre em nova aba)</span>
    </a>
    <span
      v-else
      class="inline-flex min-h-11 items-center gap-2 rounded-md bg-soft px-5 text-sm font-semibold text-ink-3">
      <Icon name="lucide:clock" class="size-4" aria-hidden="true" />
      Indisponível no momento
    </span>
  </section>
</template>
