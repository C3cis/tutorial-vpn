// oxlint-disable typescript/explicit-function-return-type typescript/explicit-module-boundary-types harlanzw/vue-no-faux-composables unicorn/max-nested-calls
import {
  array,
  check,
  forward,
  maxLength,
  nonEmpty,
  object,
  partialCheck,
  picklist,
  pipe,
  string,
  trim,
} from 'valibot'
import type { InferInput } from 'valibot'

const tagHtml = /<\/?[a-z!]/iu

function semHtml(mensagem: string) {
  return check<string, string>((texto) => !tagHtml.test(texto), mensagem)
}

function enderecoOuVazio() {
  return pipe(
    string(),
    trim(),
    check(
      (url) => url === '' || enderecoDeImagem(url),
      'Envie a imagem ou use um endereço https://',
    ),
  )
}

export function usePassoSchema() {
  const parte = pipe(
    object({ trecho: string(), significado: string() }),
    check(
      (p) => (p.trecho.trim() === '') === (p.significado.trim() === ''),
      'Preencha o trecho e o significado',
    ),
  )

  const passoSchema = pipe(
    object({
      etapa: pipe(string(), nonEmpty('Escolha a etapa')),
      tipo: picklist(['imagem', 'comando'], 'Escolha o tipo de conteúdo'),
      titulo: pipe(
        string(),
        trim(),
        nonEmpty('Preencha o título'),
        maxLength(200, 'Máximo de 200 caracteres'),
        semHtml('O título não aceita HTML'),
      ),
      texto: pipe(string(), semHtml('O texto não aceita HTML; use **negrito** para destacar')),
      imagem: enderecoOuVazio(),
      imagemAlt: string(),
      imagemExtra: enderecoOuVazio(),
      imagemExtraAlt: string(),
      legendaImagem: string(),
      comando: object({
        prompt: picklist(['$', '#']),
        etiqueta: picklist(['LEITURA', 'ALTERA']),
        texto: string(),
        partes: array(parte),
      }),
    }),
    forward(
      partialCheck(
        [['tipo'], ['imagem'], ['imagemAlt']],
        (d) => d.tipo !== 'imagem' || d.imagem.trim() === '' || d.imagemAlt.trim() !== '',
        'Descreva a imagem para quem não consegue vê-la',
      ),
      ['imagemAlt'],
    ),
    forward(
      partialCheck(
        [['tipo'], ['imagemExtra'], ['imagemExtraAlt']],
        (d) => d.tipo !== 'imagem' || d.imagemExtra.trim() === '' || d.imagemExtraAlt.trim() !== '',
        'Descreva a segunda imagem',
      ),
      ['imagemExtraAlt'],
    ),
    forward(
      partialCheck(
        [['tipo'], ['comando', 'texto']],
        (d) => d.tipo !== 'comando' || d.comando.texto.trim() !== '',
        'Preencha o comando',
      ),
      ['comando', 'texto'],
    ),
  )

  return { passoSchema }
}

export type PassoSchema = InferInput<ReturnType<typeof usePassoSchema>['passoSchema']>
