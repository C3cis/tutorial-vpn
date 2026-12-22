type TipoPasso = 'imagem' | 'comando'
type PromptComando = '$' | '#'
type EtiquetaComando = 'LEITURA' | 'ALTERA'
type TipoNota = 'info' | 'dica' | 'aviso'

interface Tutorial {
  atualizadoEm: string
  antesDeComecar: string[]
  comoLer: string
  sistemas: Sistema[]
  salvarSenha: SalvarSenha
  problemasComuns: ProblemaComum[]
  sobreOGuia: string
}

interface Sistema {
  chave: string
  ordem: number
  nome: string
  requisito: string
  app: string
  versaoConferida: string
  dataVersao: string
  introducao: string
  links: LinkSistema[]
  video: VideoSistema
  variantes: Variante[]
}

interface LinkSistema {
  chave: string
  rotulo: string
  url: string
  dica: string
}

interface VideoSistema {
  url: string
}

interface Variante {
  chave: string
  rotulo: string
  titulo: string
  texto: string
  aviso: string
  etapas: string[]
  passos: Passo[]
  notas: Nota[]
}

interface Passo {
  id: string
  etapa: string
  tipo: TipoPasso
  titulo: string
  texto: string
  imagem: string
  imagemAlt: string
  imagemExtra: string
  legendaImagem: string
  comando: Comando | null
}

interface Comando {
  prompt: PromptComando
  etiqueta: EtiquetaComando
  texto: string
  partes: ParteComando[]
}

interface ParteComando {
  trecho: string
  significado: string
}

interface Nota {
  tipo: TipoNota
  texto: string
}

interface SalvarSenha {
  titulo: string
  texto: string
  aviso: string
  rodape: string
  passos: PassoSalvarSenha[]
}

interface PassoSalvarSenha {
  texto: string
  imagem: string
}

interface ProblemaComum {
  pergunta: string
  resposta: string
}

interface EtapaProgresso {
  nome: string
  estado: 'concluida' | 'atual' | 'futura'
  inicio: number
}

type FonteVideo =
  | { tipo: 'youtube'; id: string }
  | { tipo: 'vimeo'; id: string }
  | { tipo: 'arquivo'; url: string }

interface TutorialAberto {
  sistema: string
  variante: string
  passo: string
}

interface ArquivoOvpn {
  nome: string
  url: string
  tamanho: number
  enviadoEm: string
}
