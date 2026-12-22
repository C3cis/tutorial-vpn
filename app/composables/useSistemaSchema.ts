// oxlint-disable typescript/explicit-function-return-type typescript/explicit-module-boundary-types harlanzw/vue-no-faux-composables unicorn/max-nested-calls
import {
  array,
  check,
  isoDate,
  literal,
  maxLength,
  nonEmpty,
  object,
  pipe,
  string,
  trim,
  union,
} from 'valibot'
import type { InferInput } from 'valibot'

function urlOuVazia(valida: (url: string) => boolean, mensagem: string) {
  return pipe(
    string(),
    trim(),
    check((url) => url === '' || valida(url), mensagem),
  )
}

export function useSistemaSchema() {
  const sistemaSchema = object({
    versaoConferida: pipe(
      string(),
      trim(),
      maxLength(64, 'A versão conferida pode ter no máximo 64 caracteres'),
    ),
    conferidoEm: union([literal(''), pipe(string(), isoDate('A data de conferência é inválida'))]),
    videoUrl: urlOuVazia(
      videoValido,
      'Use um vídeo do YouTube, do Vimeo ou um .mp4 do CBPF, com https://',
    ),
    links: pipe(
      array(
        object({
          chave: string(),
          rotulo: pipe(
            string(),
            trim(),
            nonEmpty('Dê um nome ao link'),
            maxLength(160, 'O nome do link pode ter no máximo 160 caracteres'),
          ),
          url: urlOuVazia(urlHttps, 'O link precisa começar com https://'),
        }),
      ),
      maxLength(10, 'Use no máximo 10 links'),
    ),
  })

  return { sistemaSchema }
}

export type SistemaSchema = InferInput<ReturnType<typeof useSistemaSchema>['sistemaSchema']>
