// Chaves dos sistemas e das variantes cadastrados no admin (vpn.sistema.chave e vpn.variante.chave).
// As regras seguem o detectarSistema de app/utils/aplicativos.ts do cloud.

// A ordem importa: o Android diz "Linux", o iPhone diz "like Mac OS X" e o ChromeOS diz "X11".
const sistemas: [RegExp, string][] = [
  [/android/iu, 'android'],
  [/iphone|ipad|ipod/iu, 'ios'],
  [/mac/iu, 'macos'],
  [/win/iu, 'windows'],
  [/cros|chrome os/iu, ''],
  [/linux|x11/iu, 'linux'],
]

// Só o Firefox empacotado pela distro costuma dizer qual é: "X11; Ubuntu; Linux x86_64".
const distros: [RegExp, string][] = [
  [/ubuntu|debian|mint|pop!?_os/iu, 'debian'],
  [/fedora|red ?hat|centos|rocky|alma/iu, 'rhel'],
]

// plataforma é o Sec-CH-UA-Platform no servidor ("macOS", com aspas) ou o
// navigator.userAgentData.platform no navegador; os dois só existem no Chromium.
export function detectarSistema(userAgent = '', plataforma = ''): string {
  const texto = `${plataforma.replaceAll('"', '')} ${userAgent}`

  return sistemas.find(([re]) => re.test(texto))?.[1] ?? ''
}

export function detectarDistro(userAgent = ''): string {
  return distros.find(([re]) => re.test(userAgent))?.[1] ?? ''
}
