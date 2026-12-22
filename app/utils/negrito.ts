interface TrechoTexto {
  texto: string
  negrito: boolean
  email: boolean
}

function ehEmail(palavra: string): boolean {
  const arroba = palavra.indexOf('@')

  return (
    arroba > 0 &&
    !palavra.includes('@', arroba + 1) &&
    palavra.slice(arroba + 1).includes('.') &&
    !palavra.endsWith('.')
  )
}

// E-mail escrito no texto (ex.: web@example.com) vira link mailto: na página. A pontuação colada no
// fim (o ponto final da frase) fica fora do link.
function separarEmails(texto: string, negrito: boolean): TrechoTexto[] {
  const trechos: TrechoTexto[] = []
  let comum = ''

  for (const palavra of texto.split(/(?<espaco>\s+)/u)) {
    const fim = palavra.search(/[.,;:!?)]*$/u)
    const nucleo = palavra.slice(0, fim)

    if (ehEmail(nucleo)) {
      if (comum) trechos.push({ texto: comum, negrito, email: false })
      trechos.push({ texto: nucleo, negrito, email: true })
      comum = palavra.slice(fim)
    } else {
      comum += palavra
    }
  }

  if (comum) trechos.push({ texto: comum, negrito, email: false })

  return trechos
}

export function trechosNegrito(texto: string): TrechoTexto[] {
  return texto
    .split(/(?<negrito>\*\*[^*]+\*\*)/u)
    .filter(Boolean)
    .flatMap((parte) =>
      parte.startsWith('**') && parte.endsWith('**') && parte.length > 4
        ? separarEmails(parte.slice(2, -2), true)
        : separarEmails(parte, false),
    )
}
