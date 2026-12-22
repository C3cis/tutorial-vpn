interface SessionRes {
  usuarioId: string
  level: Level
}

type Level = 'Administrador' | 'Comum'
