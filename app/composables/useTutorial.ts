export async function useTutorial(): Promise<{
  tutorial: Ref<Tutorial | undefined>
  erro: ComputedRef<boolean>
}> {
  const { data: tutorial, error } = await useApi<Tutorial>('/tutorial')

  const erro = computed(() => Boolean(error.value))

  return { tutorial, erro }
}
