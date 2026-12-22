const hostsDeArquivo = new Set(['assets.example.com', 'assets.example.com'])

const videoEnviado = /^\/go\/arquivo\/[\w-]+\.mp4$/u

export function fonteVideo(url: string): FonteVideo | null {
  if (videoEnviado.test(url)) return { tipo: 'arquivo', url }

  let u: URL

  try {
    u = new URL(url)
  } catch {
    return null
  }

  if (u.protocol !== 'https:' || u.username) return null

  const host = u.hostname.replace(/^www\./u, '')

  if (host === 'youtu.be') {
    const id = u.pathname.slice(1)

    return id ? { tipo: 'youtube', id } : null
  }

  if (host === 'youtube.com' || host === 'm.youtube.com' || host === 'youtube-nocookie.com') {
    const id =
      u.searchParams.get('v') ?? /^\/(?:embed|shorts)\/(?<id>[\w-]+)/u.exec(u.pathname)?.groups?.id

    return id ? { tipo: 'youtube', id } : null
  }

  if (host === 'vimeo.com' || host === 'player.vimeo.com') {
    const id = /(?<id>\d+)/u.exec(u.pathname)?.groups?.id

    return id ? { tipo: 'vimeo', id } : null
  }

  if (hostsDeArquivo.has(u.hostname) && u.pathname.toLowerCase().endsWith('.mp4')) {
    return { tipo: 'arquivo', url: u.href }
  }

  return null
}

export function videoValido(url: string): boolean {
  return fonteVideo(url) !== null
}

export function urlEmbed(fonte: FonteVideo): string {
  if (fonte.tipo === 'youtube') {
    return `https://www.youtube-nocookie.com/embed/${fonte.id}?rel=0&autoplay=1`
  }

  if (fonte.tipo === 'vimeo') {
    return `https://player.vimeo.com/video/${fonte.id}?dnt=1&autoplay=1`
  }

  return fonte.url
}
