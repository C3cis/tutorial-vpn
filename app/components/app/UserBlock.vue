<script setup lang="ts">
  defineProps({
    link: { type: String, default: '' },
  })

  const { user, logout } = useUser()
  const { proxy } = useScriptUmamiAnalytics()

  async function sair(): Promise<void> {
    proxy.track('sair', {})

    await logout()
  }
</script>

<template>
  <div class="flex items-center gap-3">
    <NuxtLink
      v-if="link"
      :to="link"
      :aria-label="`${user.usuarioId}, ${user.level}: abrir a administração`"
      class="flex min-h-11 items-center gap-3 rounded-md pr-2 text-white no-underline hover:bg-navy-2 hover:text-white focus-visible:outline-white">
      <AppAvatar :usuario-id="user.usuarioId" />
      <span class="flex flex-col leading-tight">
        <span class="text-sm font-semibold">{{ user.usuarioId }}</span>
        <span class="text-xs text-on-navy-2">{{ user.level }}</span>
      </span>
    </NuxtLink>
    <span v-else class="flex min-h-11 items-center gap-3">
      <AppAvatar :usuario-id="user.usuarioId" />
      <span class="flex flex-col leading-tight">
        <span class="text-sm font-semibold text-white">{{ user.usuarioId }}</span>
        <span class="text-xs text-on-navy-2">{{ user.level }}</span>
      </span>
    </span>
    <UiTooltip text="Sair">
      <button
        type="button"
        aria-label="Sair"
        class="grid size-11 shrink-0 cursor-pointer place-content-center rounded-md border border-navy-3 bg-transparent text-on-navy transition-colors hover:bg-navy-2 hover:text-white focus-visible:outline-white sm:size-9"
        @click="sair">
        <Icon name="lucide:log-out" class="size-4" aria-hidden="true" />
      </button>
    </UiTooltip>
  </div>
</template>
