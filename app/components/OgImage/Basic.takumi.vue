<script setup lang="ts">
  defineProps({
    title: { type: String, default: 'Instalação e conexão' },
    description: {
      type: String,
      default: 'Passo a passo para instalar e conectar a VPN do CBPF no seu computador ou celular.',
    },
  })

  const sistemas = ['Windows', 'macOS', 'Linux', 'Android', 'iPhone e iPad']
</script>

<template>
  <div class="relative flex h-157.5 w-300 overflow-hidden bg-[#0f2647] font-['IBM_Plex_Sans']">
    <div class="absolute -top-40 -right-40 h-150 w-150 rounded-full bg-[#183459]" />
    <div class="absolute top-55 -right-20 h-100 w-100 rounded-full bg-[#1f3e6b]" />

    <div class="absolute top-20 left-20 flex items-center gap-5">
      <img src="/logo-light.svg" class="h-18 w-18" />
      <span class="text-[34px] font-semibold text-white">VPN do CBPF</span>
    </div>

    <div class="absolute top-56 left-20 flex w-215 flex-col items-start">
      <span class="text-[72px] leading-[1.1] font-bold text-white">{{ title }}</span>
      <span class="mt-5 text-[30px] leading-[1.4] text-[#c3d0e6]">{{ description }}</span>
      <div class="mt-9 flex gap-3">
        <span
          v-for="sistema in sistemas"
          :key="sistema"
          class="rounded-full bg-[#2563eb] px-6 py-2 text-[22px] font-semibold text-white">
          {{ sistema }}
        </span>
      </div>
    </div>

    <div
      class="absolute bottom-0 left-0 flex h-20 w-300 items-center justify-between bg-[#0b1a30] px-20 text-[24px] text-[#9db2d4]">
      <span>Centro Brasileiro de Pesquisas Físicas</span>
      <span class="font-semibold text-white">example.com/vpn</span>
    </div>
  </div>
</template>
