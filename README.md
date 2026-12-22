# Tutorial de VPN

![Tutorial de VPN: instalação e conexão em cada sistema](.github/capa.png)

Guia passo a passo para instalar e conectar uma VPN em cada sistema operacional, com um painel em que a equipe edita todo o conteúdo sem mexer no código.

Desenvolvi este projeto no meu estágio no CBPF (Centro Brasileiro de Pesquisas Físicas), com a mentoria e a revisão da equipe web.

> **Versão de portfólio.** Publicada com autorização. A integração com o login da instituição foi retirada, e endereços e configurações foram trocados por exemplos. O histórico interno de commits e o conteúdo do tutorial não foram incluídos.

## O que ele faz

**Página pública**

- Passos separados por sistema operacional, com imagens, vídeo e comandos para copiar
- Abre no sistema que a pessoa está usando
- Página de problemas comuns

**Painel da equipe**

- Cria, edita, reordena e exclui passos
- Recebe imagens, vídeos e o arquivo de configuração
- Trabalha em rascunho: a página pública só muda quando alguém publica
- Guarda o histórico de alterações

## Tecnologias

| Parte     | Tecnologias                                           |
| --------- | ----------------------------------------------------- |
| Interface | Nuxt, Vue, TypeScript, Tailwind CSS, Reka UI, Valibot |
| API       | Go, Gin                                               |
| Dados     | PostgreSQL e armazenamento compatível com S3          |
| Ambiente  | Bun, contêiner com Caddy                              |

## Estrutura

```text
api/
  routes/        rotas públicas e da administração
  controller/    recebe a requisição e devolve a resposta
  middleware/    sessão e permissão de administrador
  tutorial/      leitura e publicação do conteúdo
  passo/         regras dos passos
  sistema/       regras dos sistemas operacionais
  ovpn/          arquivo de configuração
  historico/     registro de alterações
  s3/            envio e leitura de arquivos
  sso/           versão de demonstração do login
app/
  pages/         tutorial, problemas comuns e administração
  components/    interface pública, painel e peças reutilizáveis
  composables/   navegação, formulários e chamadas à API
```

## Minha participação

Fiz o guia, o painel de edição, o envio de arquivos e a adaptação para telas menores. A equipe web me orientou na arquitetura, no login único e na infraestrutura, e contribuiu com ajustes e com a publicação.

## Equipe

- **Cecília Russano:** guia, painel de edição, envio de arquivos e responsividade
- **Gabriel Rosa:** verificação de saúde do serviço, aviso de nova versão, atualização de dependências e publicação de versões
- **Rafael Curi Leonardo:** abertura do tutorial no sistema de quem acessa, ajustes de acesso ao painel, limpeza pós-migração e publicação das primeiras versões

O histórico interno de commits não foi publicado, por isso estas contribuições não aparecem na lista de commits.

## O que aprendi

- Separar rascunho e conteúdo publicado
- Enviar e servir arquivos com S3
- Proteger rotas por sessão e por grupo de acesso
- Diferenciar os ambientes de desenvolvimento e produção

## Como rodar

Você precisa de Bun, Go, [air](https://github.com/air-verse/air), PostgreSQL e um armazenamento compatível com S3.

```bash
cp .env.example .env   # preencha o banco e o armazenamento
bun install
bun run dev
```

O banco começa vazio, porque o conteúdo do tutorial não faz parte deste repositório. O painel fica bloqueado, já que o login real foi retirado.
