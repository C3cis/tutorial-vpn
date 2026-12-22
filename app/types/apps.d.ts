interface AppPage {
  name: string
  description: string
  url: string
  icon: string
}

interface AppsRes {
  apps: AppPage[]
  eventos: AppPage[]
  laboratorios: AppPage[]
  pesquisadores: AppPage[]
  coordenacoes: Record<string, AppPage[]>
}
