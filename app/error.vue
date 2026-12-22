<script setup lang="ts">
  import type { NuxtError } from '#app'

  const props = defineProps({
    error: { type: Object as PropType<NuxtError>, required: true },
  })

  const { isLoggedIn, logout } = useUser()

  const textos = computed(() => {
    if (props.error.statusCode === 403) {
      return {
        titulo: 'Você não tem acesso à administração',
        texto:
          'Sua conta entrou no SSO, mas não faz parte do grupo de administradores da VPN. Se precisar de acesso, peça ao suporte de TI.',
        icone: 'lucide:shield-x',
      }
    }

    if (props.error.statusCode === 503) {
      return {
        titulo: 'O login do CBPF está fora do ar',
        texto:
          'Não foi possível falar com o SSO agora. O tutorial continua disponível; tente a administração de novo em alguns minutos.',
        icone: 'lucide:cloud-off',
      }
    }

    if (props.error.statusCode === 404) {
      return {
        titulo: 'Página não encontrada',
        texto: 'O endereço não existe ou mudou.',
        icone: 'lucide:map-pin-off',
      }
    }

    return {
      titulo: 'Algo deu errado',
      texto: 'Tente de novo em instantes.',
      icone: 'lucide:triangle-alert',
    }
  })

  useSeoMeta({ title: () => textos.value.titulo })

  async function voltar(): Promise<void> {
    await clearError({ redirect: '/' })
  }
</script>

<template>
  <UiProviders>
    <main class="flex min-h-screen items-center justify-center bg-page p-4">
      <UiCard padding="lg" class="flex w-full max-w-md flex-col items-start gap-4">
        <Icon :name="textos.icone" class="size-7 text-ink-3" aria-hidden="true" />
        <div class="flex flex-col gap-1.5">
          <span class="text-xs font-bold tracking-[0.06em] text-primary uppercase">
            Erro {{ error.statusCode }}
          </span>
          <h1 class="m-0 text-xl font-bold">{{ textos.titulo }}</h1>
          <p class="m-0 text-[15px] leading-relaxed text-ink-2">{{ textos.texto }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <UiButton @click="voltar">Voltar ao tutorial</UiButton>
          <UiButton
            v-if="error.statusCode === 403 && isLoggedIn"
            variant="secondary"
            @click="logout">
            Sair e entrar com outra conta
          </UiButton>
        </div>
      </UiCard>
    </main>
  </UiProviders>
</template>
