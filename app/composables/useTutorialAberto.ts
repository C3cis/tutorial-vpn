export function useTutorialAberto(): Ref<TutorialAberto> {
  return useState<TutorialAberto>('tutorial-aberto', () => ({
    sistema: '',
    variante: '',
    passo: '',
  }))
}
