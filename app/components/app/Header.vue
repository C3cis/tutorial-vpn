<script setup lang="ts">
  import { getAssetsUrl } from '~/utils/servidores'

  const { production } = useRuntimeConfig().public
  const { assetsApiUrl } = getAssetsUrl(production)

  const slots = useSlots()
  const { user, isLoggedIn } = useUser()
  const { proxy } = useScriptUmamiAnalytics()

  const admin = computed(() => user.value.level === 'Administrador')

  function entrar(): void {
    proxy.track('login', {})
  }
</script>

<template>
  <header class="bg-navy text-white">
    <div
      class="mx-auto flex largura-site flex-wrap items-center justify-between gap-3 px-4 pt-4 pb-[18px] sm:px-6">
      <NuxtLink to="/" class="flex items-center gap-3 text-white no-underline hover:text-white">
        <img :src="`${assetsApiUrl}/logos/vpn.svg`" alt="" width="40" height="40" class="size-10" />
        <span class="text-base font-semibold">
          VPN do CBPF
          <span class="hidden font-normal text-on-navy-2 sm:inline">· instalação e conexão</span>
        </span>
      </NuxtLink>
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <NuxtLink
          to="/problemas-comuns"
          class="flex min-h-11 items-center px-3 text-on-navy no-underline hover:text-white aria-[current=page]:font-semibold aria-[current=page]:text-white">
          Problemas comuns
        </NuxtLink>
        <AppProjects />
        <NuxtLink
          v-if="!isLoggedIn"
          to="/adm"
          class="flex min-h-11 items-center rounded-md border border-navy-3 px-3 text-on-navy no-underline hover:bg-navy-2 hover:text-white focus-visible:outline-white sm:min-h-9"
          @click="entrar">
          Login
        </NuxtLink>
        <AppUserBlock v-else :link="admin ? '/adm' : ''" class="ml-1" />
      </div>
    </div>

    <div v-if="slots.default" class="mx-auto largura-site px-4 sm:px-6">
      <slot />
    </div>

    <AdminBar v-if="admin" />
  </header>
</template>
