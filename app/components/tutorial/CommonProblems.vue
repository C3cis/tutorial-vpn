<script setup lang="ts">
  const props = defineProps({
    problemas: { type: Array as PropType<ProblemaComum[]>, default: () => [] },
    salvarSenha: { type: Object as PropType<SalvarSenha>, default: undefined },
    nivel: { type: String as PropType<'h1' | 'h2'>, default: 'h2' },
  })

  const SALVAR_SENHA = 'salvar-senha'

  // O passo a passo de salvar a senha é fixo e entra como uma pergunta, logo depois da de usuário
  // e senha.
  const itens = computed<UiAccordionItem[]>(() => {
    const lista = props.problemas.map((p, i) => ({
      value: `problema-${i}`,
      titulo: p.pergunta,
      texto: p.resposta,
    }))

    if (props.salvarSenha?.passos.length) {
      lista.splice(2, 0, {
        value: SALVAR_SENHA,
        titulo: 'Como eu salvo a senha para automatizar a autenticação?',
        texto: '',
      })
    }

    return lista
  })
</script>

<template>
  <UiCard
    id="problemas-comuns"
    as="section"
    padding="lg"
    aria-labelledby="problemas-comuns-titulo"
    class="flex flex-col gap-3">
    <component :is="nivel" id="problemas-comuns-titulo" class="m-0 text-xl font-bold">
      Problemas comuns
    </component>
    <UiAccordion :items="itens">
      <template #conteudo="{ item }">
        <TutorialSavePassword
          v-if="item.value === SALVAR_SENHA && salvarSenha"
          :conteudo="salvarSenha" />
        <TutorialRichText v-else :texto="item.texto" class="m-0" />
      </template>
    </UiAccordion>
  </UiCard>
</template>
