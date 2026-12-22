interface SistemaDetectado {
  sistema: string
  distro: string
}

// Sistema de quem abriu a página, para o tutorial já abrir nele. Calculado no servidor pelos
// cabeçalhos e repassado ao cliente pelo useState, então a hidratação não troca de aba.
export function useSistemaDetectado(): Ref<SistemaDetectado> {
  const detectado = useState<SistemaDetectado>('sistema-detectado', () => {
    const agente = import.meta.client
      ? (navigator as Navigator & { userAgentData?: { platform: string } }).userAgentData
      : undefined
    const headers = import.meta.server
      ? useRequestHeaders(['user-agent', 'sec-ch-ua-platform'])
      : { 'user-agent': navigator.userAgent, 'sec-ch-ua-platform': agente?.platform ?? '' }
    const ua = headers['user-agent'] ?? ''

    return {
      sistema: detectarSistema(ua, headers['sec-ch-ua-platform']),
      distro: detectarDistro(ua),
    }
  })

  // O Safari do iPad se apresenta como Mac; só o toque denuncia, e isso só existe no navegador.
  onMounted(() => {
    if (detectado.value.sistema === 'macos' && navigator.maxTouchPoints > 1) {
      detectado.value = { ...detectado.value, sistema: 'ios' }
    }
  })

  return detectado
}
