interface SistemaResumo {
  chave: string
  nome: string
  faltando: number
  publicadoEm: string | null
  pendente: boolean
}

interface SistemaRascunho {
  chave: string
  nome: string
  versaoConferida: string
  conferidoEm: string
  videoUrl: string
  links: LinkSistema[]
  atualizadoEm: string
  atualizadoPor: string
  publicadoEm: string | null
  publicadoPor: string
  pendente: boolean
}

interface MudancaHistorico {
  campo: string
  antes: unknown
  depois: unknown
}

type AcaoHistorico =
  | 'salvar_rascunho'
  | 'publicar'
  | 'enviar_imagem'
  | 'reordenar'
  | 'criar_passo'
  | 'editar_passo'
  | 'excluir_passo'
  | 'editar_pagina'
  | 'enviar_ovpn'

interface HistoricoItem {
  id: string
  usuario: string
  acao: AcaoHistorico
  alvo: string
  descricao: string
  diferenca: MudancaHistorico[] | null
  criadoEm: string
}

interface VarianteResumo {
  chave: string
  rotulo: string
  titulo: string
  texto: string
  aviso: string
}

interface DadosPasso {
  etapa: string
  tipo: TipoPasso
  titulo: string
  texto: string
  imagem: string
  imagemAlt: string
  imagemExtra: string
  imagemExtraAlt: string
  legendaImagem: string
  comando: Comando | null
}

interface PassoEditor extends DadosPasso {
  id: string
}

interface EditorTutorial {
  sistema: string
  nome: string
  requisito: string
  introducao: string
  variante: string
  variantes: VarianteResumo[]
  etapas: string[]
  passos: PassoEditor[]
  publicadoEm: string | null
  pendente: boolean
}

interface OvpnEnviadoRes {
  message: string
  arquivo: ArquivoOvpn
}

interface ArquivoEnviadoRes {
  message: string
  url: string
}
