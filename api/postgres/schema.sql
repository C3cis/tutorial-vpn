CREATE SCHEMA IF NOT EXISTS vpn;

CREATE OR REPLACE FUNCTION vpn.atualiza_atualizado_em() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.atualizado_em := now();

    RETURN NEW;
END $$;

-- As tabelas de sistema até pagina guardam o RASCUNHO, que é o que a administração edita.
-- Publicar monta um snapshot em vpn.publicacao, e a página pública só lê de lá.

CREATE TABLE IF NOT EXISTS vpn.sistema (
    id                uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    chave             varchar(16)   NOT NULL,
    ordem             smallint      NOT NULL,
    nome              varchar(64)   NOT NULL,
    requisito         varchar(160)  NOT NULL,
    app               varchar(160)  NOT NULL,
    versao_conferida  varchar(64),
    conferido_em      date,
    introducao        text          NOT NULL DEFAULT '',
    video_url         varchar(2048),
    atualizado_por    varchar(64)   NOT NULL,
    criado_em         timestamptz   NOT NULL DEFAULT now(),
    atualizado_em     timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT sistema_chave_uk          UNIQUE (chave),
    CONSTRAINT sistema_ordem_uk          UNIQUE (ordem) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT sistema_chave_ck          CHECK (chave ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT sistema_nome_ck           CHECK (btrim(nome) <> ''),
    CONSTRAINT sistema_requisito_ck      CHECK (btrim(requisito) <> ''),
    CONSTRAINT sistema_app_ck            CHECK (btrim(app) <> ''),
    CONSTRAINT sistema_video_url_ck      CHECK (video_url IS NULL OR video_url ~ '^(https://|/go/arquivo/)')
);

ALTER TABLE vpn.sistema DROP COLUMN IF EXISTS video_duracao;

-- Vídeo enviado pelo admin fica no S3 e é servido pela API em /go/arquivo/. Recriar a regra
-- atualiza bancos criados antes dela.
ALTER TABLE vpn.sistema DROP CONSTRAINT IF EXISTS sistema_video_url_ck;
ALTER TABLE vpn.sistema ADD CONSTRAINT sistema_video_url_ck
    CHECK (video_url IS NULL OR video_url ~ '^(https://|/go/arquivo/)');

CREATE OR REPLACE TRIGGER sistema_atualizado_em
    BEFORE UPDATE ON vpn.sistema
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- URL vazia é permitida (NULL): aparece como "falta link" no admin, nunca é inventada.
CREATE TABLE IF NOT EXISTS vpn.sistema_link (
    id             uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    sistema_id     uuid          NOT NULL,
    chave          varchar(64)   NOT NULL,
    rotulo         varchar(160)  NOT NULL,
    url            varchar(2048),
    dica           varchar(300)  NOT NULL DEFAULT '',
    ordem          smallint      NOT NULL,
    criado_em      timestamptz   NOT NULL DEFAULT now(),
    atualizado_em  timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT sistema_link_sistema_fk  FOREIGN KEY (sistema_id) REFERENCES vpn.sistema (id) ON DELETE CASCADE,
    CONSTRAINT sistema_link_chave_uk    UNIQUE (sistema_id, chave),
    CONSTRAINT sistema_link_chave_ck    CHECK (chave ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT sistema_link_rotulo_ck   CHECK (btrim(rotulo) <> ''),
    CONSTRAINT sistema_link_url_ck      CHECK (url IS NULL OR url ~ '^https://')
);

CREATE OR REPLACE TRIGGER sistema_link_atualizado_em
    BEFORE UPDATE ON vpn.sistema_link
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- Etapas do sistema (Instalar, Importar, Conectar / Terminal, Plugin…).
CREATE TABLE IF NOT EXISTS vpn.etapa (
    id               uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    sistema_id       uuid          NOT NULL,
    nome             varchar(64)   NOT NULL,
    ordem            smallint      NOT NULL,
    criado_em        timestamptz   NOT NULL DEFAULT now(),
    atualizado_em    timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT etapa_sistema_fk          FOREIGN KEY (sistema_id) REFERENCES vpn.sistema (id) ON DELETE CASCADE,
    CONSTRAINT etapa_nome_uk             UNIQUE (sistema_id, nome),
    CONSTRAINT etapa_sistema_id_uk       UNIQUE (sistema_id, id),
    CONSTRAINT etapa_nome_ck             CHECK (btrim(nome) <> '')
);

ALTER TABLE vpn.etapa DROP COLUMN IF EXISTS capitulo_inicio;

CREATE OR REPLACE TRIGGER etapa_atualizado_em
    BEFORE UPDATE ON vpn.etapa
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- padrao (Windows, macOS, celulares) · debian | rhel | comum | terminal (Linux).
-- "comum" vem depois de debian e de rhel; "terminal" é a seção opcional.
CREATE TABLE IF NOT EXISTS vpn.variante (
    id             uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    sistema_id     uuid          NOT NULL,
    chave          varchar(32)   NOT NULL,
    rotulo         varchar(64)   NOT NULL DEFAULT '',
    titulo         varchar(200)  NOT NULL DEFAULT '',
    texto          text          NOT NULL DEFAULT '',
    aviso          text          NOT NULL DEFAULT '',
    ordem          smallint      NOT NULL,
    criado_em      timestamptz   NOT NULL DEFAULT now(),
    atualizado_em  timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT variante_sistema_fk     FOREIGN KEY (sistema_id) REFERENCES vpn.sistema (id) ON DELETE CASCADE,
    CONSTRAINT variante_chave_uk       UNIQUE (sistema_id, chave),
    CONSTRAINT variante_sistema_id_uk  UNIQUE (sistema_id, id),
    CONSTRAINT variante_chave_ck       CHECK (chave ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

CREATE OR REPLACE TRIGGER variante_atualizado_em
    BEFORE UPDATE ON vpn.variante
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- sistema_id é redundante de propósito: com ele as duas chaves compostas garantem que a
-- variante e a etapa do passo são do mesmo sistema. passo_etapa_fk é conferida no commit: apagar
-- uma etapa com passos falha, mas apagar o sistema passa (a cascata pela variante leva os passos).
CREATE TABLE IF NOT EXISTS vpn.passo (
    id                        uuid           PRIMARY KEY DEFAULT gen_random_uuid(),
    sistema_id                uuid           NOT NULL,
    variante_id               uuid           NOT NULL,
    etapa_id                  uuid           NOT NULL,
    ordem                     integer        NOT NULL,
    tipo                      varchar(8)     NOT NULL,
    titulo                    varchar(200)   NOT NULL,
    texto                     text           NOT NULL DEFAULT '',
    imagem_url                varchar(2048),
    imagem_alt                varchar(300),
    imagem_extra_url          varchar(2048),
    imagem_extra_alt          varchar(300),
    legenda_imagem            varchar(300)   NOT NULL DEFAULT '',
    comando_prompt            char(1),
    comando_etiqueta          varchar(8),
    comando_texto             text,
    atualizado_por            varchar(64)    NOT NULL,
    criado_em                 timestamptz    NOT NULL DEFAULT now(),
    atualizado_em             timestamptz    NOT NULL DEFAULT now(),
    CONSTRAINT passo_variante_fk         FOREIGN KEY (sistema_id, variante_id) REFERENCES vpn.variante (sistema_id, id) ON DELETE CASCADE,
    CONSTRAINT passo_etapa_fk            FOREIGN KEY (sistema_id, etapa_id) REFERENCES vpn.etapa (sistema_id, id) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT passo_ordem_uk            UNIQUE (variante_id, ordem) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT passo_tipo_ck             CHECK (tipo IN ('imagem', 'comando')),
    CONSTRAINT passo_titulo_ck           CHECK (btrim(titulo) <> ''),
    CONSTRAINT passo_imagem_url_ck       CHECK (imagem_url IS NULL OR imagem_url ~ '^(/|https://)'),
    CONSTRAINT passo_imagem_extra_url_ck CHECK (imagem_extra_url IS NULL OR imagem_extra_url ~ '^(/|https://)'),
    CONSTRAINT passo_imagem_alt_ck       CHECK (imagem_url IS NULL OR btrim(COALESCE(imagem_alt, '')) <> ''),
    CONSTRAINT passo_imagem_extra_alt_ck CHECK (imagem_extra_url IS NULL OR btrim(COALESCE(imagem_extra_alt, '')) <> ''),
    CONSTRAINT passo_comando_prompt_ck   CHECK (comando_prompt IS NULL OR comando_prompt IN ('$', '#')),
    CONSTRAINT passo_comando_etiqueta_ck CHECK (comando_etiqueta IS NULL OR comando_etiqueta IN ('LEITURA', 'ALTERA')),
    CONSTRAINT passo_comando_ck          CHECK (
        (tipo = 'comando' AND comando_prompt IS NOT NULL AND comando_etiqueta IS NOT NULL AND btrim(COALESCE(comando_texto, '')) <> '')
        OR (tipo = 'imagem' AND comando_prompt IS NULL AND comando_etiqueta IS NULL AND comando_texto IS NULL)
    )
);

ALTER TABLE vpn.passo DROP COLUMN IF EXISTS mostrar_tabela_codinomes;

CREATE INDEX IF NOT EXISTS passo_etapa_idx ON vpn.passo (etapa_id);

CREATE OR REPLACE TRIGGER passo_atualizado_em
    BEFORE UPDATE ON vpn.passo
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- "O que cada parte faz" de um passo de comando.
CREATE TABLE IF NOT EXISTS vpn.parte_comando (
    id           uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    passo_id     uuid          NOT NULL,
    ordem        smallint      NOT NULL,
    trecho       varchar(300)  NOT NULL,
    significado  text          NOT NULL,
    CONSTRAINT parte_comando_passo_fk       FOREIGN KEY (passo_id) REFERENCES vpn.passo (id) ON DELETE CASCADE,
    CONSTRAINT parte_comando_ordem_uk       UNIQUE (passo_id, ordem) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT parte_comando_trecho_ck      CHECK (btrim(trecho) <> ''),
    CONSTRAINT parte_comando_significado_ck CHECK (btrim(significado) <> '')
);

CREATE TABLE IF NOT EXISTS vpn.nota (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    variante_id    uuid         NOT NULL,
    tipo           varchar(8)   NOT NULL,
    texto          text         NOT NULL,
    ordem          smallint     NOT NULL,
    criado_em      timestamptz  NOT NULL DEFAULT now(),
    atualizado_em  timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT nota_variante_fk  FOREIGN KEY (variante_id) REFERENCES vpn.variante (id) ON DELETE CASCADE,
    CONSTRAINT nota_ordem_uk     UNIQUE (variante_id, ordem) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT nota_tipo_ck      CHECK (tipo IN ('info', 'dica', 'aviso')),
    CONSTRAINT nota_texto_ck     CHECK (btrim(texto) <> '')
);

CREATE OR REPLACE TRIGGER nota_atualizado_em
    BEFORE UPDATE ON vpn.nota
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

DROP TABLE IF EXISTS vpn.codinome;

-- Conteúdo fixo, igual para todos os sistemas. Formato de "conteudo" por chave:
--   antes-de-comecar  ["texto", ...]
--   como-ler          "texto"
--   salvar-senha      { titulo, texto, aviso, rodape, passos: [{ texto, imagem }] }
--   problemas-comuns  [{ pergunta, resposta }]
--   sobre-o-guia      { texto, atualizadoEm }
CREATE TABLE IF NOT EXISTS vpn.pagina (
    id              uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    chave           varchar(32)  NOT NULL,
    conteudo        jsonb        NOT NULL,
    atualizado_por  varchar(64)  NOT NULL,
    criado_em       timestamptz  NOT NULL DEFAULT now(),
    atualizado_em   timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT pagina_chave_uk  UNIQUE (chave),
    CONSTRAINT pagina_chave_ck  CHECK (chave IN ('antes-de-comecar', 'como-ler', 'salvar-senha', 'problemas-comuns', 'sobre-o-guia'))
);

CREATE OR REPLACE TRIGGER pagina_atualizado_em
    BEFORE UPDATE ON vpn.pagina
    FOR EACH ROW EXECUTE FUNCTION vpn.atualiza_atualizado_em();

-- A "edição impressa": o snapshot do sistema inteiro (ou das páginas fixas) no momento em que
-- foi publicado. Não se edita; cada publicação é uma linha nova, e a pública lê a mais recente.
CREATE TABLE IF NOT EXISTS vpn.publicacao (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    escopo         varchar(32)  NOT NULL,
    conteudo       jsonb        NOT NULL,
    publicado_por  varchar(64)  NOT NULL,
    publicado_em   timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT publicacao_escopo_ck   CHECK (escopo ~ '^(sistema:[a-z0-9]+(-[a-z0-9]+)*|paginas)$'),
    CONSTRAINT publicacao_conteudo_ck CHECK (jsonb_typeof(conteudo) = 'object')
);

CREATE INDEX IF NOT EXISTS publicacao_escopo_idx ON vpn.publicacao (escopo, publicado_em DESC);

CREATE TABLE IF NOT EXISTS vpn.log_auditoria (
    id         uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario    varchar(64)   NOT NULL,
    acao       varchar(24)   NOT NULL,
    alvo       varchar(128)  NOT NULL,
    descricao  text          NOT NULL,
    diferenca  jsonb,
    ip         inet,
    criado_em  timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT log_auditoria_acao_ck CHECK (acao IN (
        'salvar_rascunho', 'publicar', 'enviar_imagem', 'reordenar',
        'criar_passo', 'editar_passo', 'excluir_passo', 'editar_pagina', 'enviar_ovpn'
    ))
);

-- Recriar a regra atualiza bancos criados antes de "enviar_ovpn".
ALTER TABLE vpn.log_auditoria DROP CONSTRAINT IF EXISTS log_auditoria_acao_ck;
ALTER TABLE vpn.log_auditoria ADD CONSTRAINT log_auditoria_acao_ck CHECK (acao IN (
    'salvar_rascunho', 'publicar', 'enviar_imagem', 'reordenar',
    'criar_passo', 'editar_passo', 'excluir_passo', 'editar_pagina', 'enviar_ovpn'
));

CREATE INDEX IF NOT EXISTS log_auditoria_criado_em_idx ON vpn.log_auditoria (criado_em DESC);
CREATE INDEX IF NOT EXISTS log_auditoria_usuario_idx   ON vpn.log_auditoria (usuario, criado_em DESC);
CREATE INDEX IF NOT EXISTS log_auditoria_alvo_idx      ON vpn.log_auditoria (alvo, criado_em DESC);

-- O arquivo de configuração .ovpn que o usuário importa no OpenVPN: enviado pelo admin (fica no
-- S3, em "objeto") ou um link externo ("url"). Cada troca é uma linha nova e vale na hora, sem
-- publicação: a página pública oferece sempre a mais recente.
CREATE TABLE IF NOT EXISTS vpn.ovpn (
    id           uuid           PRIMARY KEY DEFAULT gen_random_uuid(),
    nome         varchar(128)   NOT NULL,
    objeto       varchar(255),
    url          varchar(2048),
    tamanho      bigint,
    enviado_por  varchar(64)    NOT NULL,
    enviado_em   timestamptz    NOT NULL DEFAULT now(),
    CONSTRAINT ovpn_nome_ck     CHECK (nome ~ '^[A-Za-z0-9_.-]+\.ovpn$'),
    CONSTRAINT ovpn_origem_ck   CHECK ((objeto IS NULL) <> (url IS NULL)),
    CONSTRAINT ovpn_url_ck      CHECK (url IS NULL OR url ~ '^https://'),
    CONSTRAINT ovpn_tamanho_ck  CHECK (tamanho IS NULL OR tamanho > 0)
);

CREATE INDEX IF NOT EXISTS ovpn_enviado_em_idx ON vpn.ovpn (enviado_em DESC);
