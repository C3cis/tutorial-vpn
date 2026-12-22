<script setup lang="ts">
  const { version } = useRuntimeConfig().public
</script>

<template>
  <footer class="border-t border-line bg-surface">
    <div
      class="mx-auto flex largura-site flex-wrap justify-between gap-2 px-4 py-4 text-xs text-ink-3 sm:px-6">
      <span>© {{ new Date().getFullYear() }} Centro Brasileiro de Pesquisas Físicas</span>
      <span>Coordenação de Desenvolvimento Tecnológico - WEB - v{{ version }}</span>
    </div>
  </footer>
</template>
