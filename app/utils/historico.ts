const acoes: Record<AcaoHistorico, { rotulo: string; classe: string }> = {
  publicar: { rotulo: 'Publicou', classe: 'bg-ok-bg text-ok-fg' },
  salvar_rascunho: { rotulo: 'Salvou rascunho', classe: 'bg-primary-50 text-primary-hover' },
  enviar_imagem: { rotulo: 'Enviou imagem', classe: 'bg-soft text-ink-2' },
  reordenar: { rotulo: 'Reordenou', classe: 'bg-soft text-ink-2' },
  criar_passo: { rotulo: 'Criou passo', classe: 'bg-primary-50 text-primary-hover' },
  editar_passo: { rotulo: 'Editou passo', classe: 'bg-primary-50 text-primary-hover' },
  excluir_passo: { rotulo: 'Excluiu passo', classe: 'bg-[#fdf3f2] text-danger-fg' },
  editar_pagina: { rotulo: 'Editou página', classe: 'bg-primary-50 text-primary-hover' },
  enviar_ovpn: { rotulo: 'Atualizou o .ovpn', classe: 'bg-ok-bg text-ok-fg' },
}

const nomesCampo: Record<string, string> = {
  app: 'Aplicativo',
  comando: 'Comando',
  conferidoEm: 'Conferido em',
  dataVersao: 'Conferido em',
  etapa: 'Etapa',
  etapas: 'Etapas',
  etiqueta: 'Etiqueta',
  imagem: 'Imagem',
  imagemAlt: 'Texto alternativo',
  imagemExtra: 'Segunda imagem',
  imagemExtraAlt: 'Texto alternativo da segunda imagem',
  introducao: 'Texto de abertura',
  legendaImagem: 'Legenda',
  links: 'Links',
  nome: 'Nome',
  notas: 'Notas',
  partes: 'Partes do comando',
  passos: 'Passo',
  prompt: 'Usuário do comando',
  requisito: 'Subtítulo',
  rotulo: 'Nome',
  texto: 'Texto',
  tipo: 'Tipo',
  titulo: 'Título',
  aviso: 'Aviso',
  url: 'Endereço',
  variantes: 'Seção',
  versaoConferida: 'Versão conferida',
  video: 'Vídeo',
  videoUrl: 'Vídeo',
}

const nomesSecao: Record<string, string> = {
  comum: 'Passos comuns',
  debian: 'Debian/Ubuntu',
  padrao: 'Tutorial',
  rhel: 'Red Hat',
  terminal: 'Tutorial extra',
}

function trechoCampo(trecho: string): string {
  const abre = trecho.indexOf('[')
  const comChave = abre > 0 && trecho.endsWith(']')
  const nome = comChave ? trecho.slice(0, abre) : trecho
  const chave = comChave ? trecho.slice(abre + 1, -1) : undefined
  const rotulo = nomesCampo[nome] ?? nome

  if (chave === undefined) return rotulo
  if (nome === 'variantes' && nomesSecao[chave]) return nomesSecao[chave]
  if (/^\d+$/u.test(chave)) return `${rotulo} ${Number(chave) + 1}`
  if (nome === 'passos') return rotulo

  return `${rotulo} ${chave}`
}

function resumoItem(item: unknown): string {
  if (typeof item !== 'object' || item === null) return String(item)

  const campos = new Map(Object.entries(item))

  for (const chave of ['titulo', 'rotulo', 'trecho', 'texto', 'nome']) {
    const valor: unknown = campos.get(chave)

    if (typeof valor === 'string' && valor) return valor
  }

  return JSON.stringify(item)
}

export function acaoHistorico(acao: AcaoHistorico): { rotulo: string; classe: string } {
  return acoes[acao]
}

// "variantes[terminal].passos[<id>].titulo" vira "Tutorial extra › Passo › Título".
export function campoHistorico(campo: string): string {
  return campo
    .split('.')
    .map((t) => trechoCampo(t))
    .join(' › ')
}

export function valorHistorico(valor: unknown): string {
  if (valor === null || valor === undefined || valor === '') return '(vazio)'
  if (typeof valor === 'string') return valor
  if (typeof valor === 'number' || typeof valor === 'boolean') return String(valor)

  if (Array.isArray(valor)) {
    if (valor.length === 0) return '(nenhum)'
    if (valor.every((v) => typeof v === 'string')) return valor.join(', ')

    return `${valor.length} ${valor.length === 1 ? 'item' : 'itens'}: ${valor.map((v) => resumoItem(v)).join('; ')}`
  }

  return resumoItem(valor)
}
