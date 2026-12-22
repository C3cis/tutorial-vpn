import type { LocationQueryValue } from 'vue-router'

interface NavegacaoTutorial {
  sistemas: ComputedRef<Sistema[]>
  sistema: ComputedRef<Sistema | undefined>
  variantesPrincipais: ComputedRef<Variante[]>
  variante: ComputedRef<Variante | undefined>
  varianteTerminal: ComputedRef<Variante | undefined>
  passos: ComputedRef<Passo[]>
  indice: ComputedRef<number>
  passo: ComputedRef<Passo | undefined>
  etapas: ComputedRef<EtapaProgresso[]>
  progresso: ComputedRef<number>
  escolherSistema: (id: string) => Promise<void>
  escolherVariante: (id: string) => Promise<void>
  irPara: (i: number) => Promise<void>
}

const variantesExtras = new Set(['comum', 'terminal'])

function primeiro(valor: LocationQueryValue | LocationQueryValue[] | undefined): string {
  const v = Array.isArray(valor) ? valor[0] : valor

  return typeof v === 'string' ? v : ''
}

export function montarPassos(sistema: Sistema, varianteId: string): Passo[] {
  const variante = sistema.variantes.find((v) => v.chave === varianteId)
  const comum = sistema.variantes.find((v) => v.chave === 'comum')

  return [...(variante?.passos ?? []), ...(comum?.passos ?? [])]
}

export function montarEtapas(passos: Passo[], indice: number): EtapaProgresso[] {
  const nomes = [...new Set(passos.map((p) => p.etapa))]
  const atual = nomes.indexOf(passos[indice]?.etapa ?? '')

  return nomes.map((nome, i) => {
    let estado: EtapaProgresso['estado'] = 'futura'

    if (i < atual) estado = 'concluida'
    else if (i === atual) estado = 'atual'

    return { nome, estado, inicio: passos.findIndex((p) => p.etapa === nome) }
  })
}

export function useNavegacaoTutorial(tutorial: Ref<Tutorial | undefined>): NavegacaoTutorial {
  const route = useRoute()
  const detectado = useSistemaDetectado()

  const sistemas = computed(() => tutorial.value?.sistemas ?? [])

  const sistema = computed<Sistema | undefined>(() => {
    const id = primeiro(route.query.so)

    return (
      sistemas.value.find((s) => s.chave === id) ??
      sistemas.value.find((s) => s.chave === detectado.value.sistema) ??
      sistemas.value[0]
    )
  })

  const variantesPrincipais = computed(() =>
    (sistema.value?.variantes ?? []).filter((v) => !variantesExtras.has(v.chave)),
  )

  const variante = computed<Variante | undefined>(() => {
    const id = primeiro(route.query.distro)

    return (
      variantesPrincipais.value.find((v) => v.chave === id) ??
      variantesPrincipais.value.find((v) => v.chave === detectado.value.distro) ??
      variantesPrincipais.value[0]
    )
  })

  const varianteTerminal = computed(() =>
    sistema.value?.variantes.find((v) => v.chave === 'terminal'),
  )

  const passos = computed(() =>
    sistema.value && variante.value ? montarPassos(sistema.value, variante.value.chave) : [],
  )

  const indice = computed(() => {
    const n = Math.trunc(Number(primeiro(route.query.passo)))

    if (Number.isNaN(n)) return 0

    return Math.min(Math.max(n - 1, 0), Math.max(passos.value.length - 1, 0))
  })

  const passo = computed(() => passos.value[indice.value])
  const etapas = computed(() => montarEtapas(passos.value, indice.value))
  const progresso = computed(() =>
    passos.value.length > 0 ? Math.round(((indice.value + 1) / passos.value.length) * 100) : 0,
  )

  async function atualizar(query: Record<string, string | undefined>): Promise<void> {
    await navigateTo({ query: { ...route.query, ...query } }, { replace: true })
  }

  async function escolherSistema(id: string): Promise<void> {
    await atualizar({ so: id, distro: undefined, passo: undefined })
  }

  async function escolherVariante(id: string): Promise<void> {
    await atualizar({ distro: id, passo: undefined })
  }

  async function irPara(i: number): Promise<void> {
    const destino = Math.min(Math.max(i, 0), passos.value.length - 1)

    await atualizar({ passo: destino > 0 ? String(destino + 1) : undefined })
  }

  return {
    sistemas,
    sistema,
    variantesPrincipais,
    variante,
    varianteTerminal,
    passos,
    indice,
    passo,
    etapas,
    progresso,
    escolherSistema,
    escolherVariante,
    irPara,
  }
}
