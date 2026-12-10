-- Schema do dom-educ
-- Versão atual: 1
--
-- Todas as tabelas do projeto são criados na Fase 1, mesmo as que só serão
-- usadas nas Fases 3 e 4 (ocorrencias, clippings), para evitar migrations
-- intermediárias. As tabelas não usadas ficam vazias até a fase correspondente.

-- documents: um registro por arquivo .txt indexado
CREATE TABLE IF NOT EXISTS documents (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    caminho             TEXT    NOT NULL UNIQUE,
    hash_arquivo        TEXT    NOT NULL,
    data_publicacao     TEXT    NOT NULL,           -- ISO YYYY-MM-DD, extraída do nome do arquivo
    edicao              INTEGER,                    -- NULL = pendente de extração
    edicao_pendente     INTEGER NOT NULL DEFAULT 0, -- 0 = ok, 1 = precisa revisão manual
    texto_original      TEXT    NOT NULL,           -- texto como veio (exibição fiel)
    texto_normalizado   TEXT    NOT NULL,           -- texto com hifenização corrigida (indexação)
    indexado_em         TEXT    NOT NULL            -- ISO 8601 timestamp
);

CREATE INDEX IF NOT EXISTS idx_documents_data ON documents(data_publicacao);
CREATE INDEX IF NOT EXISTS idx_documents_edicao_pendente ON documents(edicao_pendente);

-- documents_fts: índice full-text FTS5 (conteúdo externo)

-- Usa content='documents' para não duplicar o texto. O FTS5 referencia
-- a coluna texto_normalizado da tabela documents via content_rowid='id'.
-- tokenize='unicode61 remove_diacritics 2' remove acentos na indexação,
-- então buscar "governo" encontra "Governo" e "GOVERNO".
CREATE VIRTUAL TABLE IF NOT EXISTS documents_fts USING fts5(
    texto_normalizado,
    content='documents',
    content_rowid='id',
    tokenize='unicode61 remove_diacritics 2'
);

-- atos: blocos segmentados (decreto, portaria, extrato, etc.)
CREATE TABLE IF NOT EXISTS atos (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    document_id     INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    tipo            TEXT    NOT NULL,           -- decreto, portaria, extrato, notificacao, despacho, edital, aviso, resolucao, pauta
    numero          TEXT,                       -- "40.225", "1457", NULL quando não aplicável
    data_ato        TEXT,                       -- ISO YYYY-MM-DD (pode diferir da publicação)
    offset_inicio   INTEGER NOT NULL,           -- posição no texto_original do documento
    offset_fim      INTEGER NOT NULL,           -- posição no texto_original do documento
    texto           TEXT    NOT NULL            -- texto do bloco já recortado
);

CREATE INDEX IF NOT EXISTS idx_atos_doc ON atos(document_id);
CREATE INDEX IF NOT EXISTS idx_atos_tipo ON atos(tipo);

-- ocorrencias: cache de posições de busca (Fase 3)

-- Guarda onde cada termo apareceu em cada documento. Útil para o leitor
-- pular direto para as ocorrências sem reprocessar o FTS.
CREATE TABLE IF NOT EXISTS ocorrencias (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    document_id   INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    termo         TEXT    NOT NULL,
    posicao       INTEGER NOT NULL,                     -- byte offset no texto_original
    criado_em     TEXT    NOT NULL                      -- ISO 8601 timestamp
);

CREATE INDEX IF NOT EXISTS idx_ocorrencias_doc ON ocorrencias(document_id);

-- clippings: prancheta persistente (Fase 4)
CREATE TABLE IF NOT EXISTS clippings (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    document_id         INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    ato_id              INTEGER REFERENCES atos(id) ON DELETE SET NULL,
    texto               TEXT    NOT NULL,
    edicao              INTEGER,
    data_publicacao     TEXT,
    tipo_origem         TEXT    NOT NULL,                   -- 'ato' ou 'selecao_livre'
    ordem               INTEGER NOT NULL,                   -- posição na prancheta
    criado_em           TEXT    NOT NULL                    -- ISO 8601 timestamp
);

CREATE INDEX IF NOT EXISTS idx_clippings_ordem ON clippings(ordem);

-- schema_version: controle de migrations

-- uma linha só. db.go compara o valor com a versão embutida no código
-- para decidir se aplica migrations futuras.
CREATE TABLE IF NOT EXISTS schema_version (
    versao INTEGER NOT NULL
);

-- inicializa com versão 1 (só se a tabela estiver vazia).
INSERT INTO schema_version (versao)
SELECT 1
WHERE NOT EXISTS (SELECT 1 FROM schema_version);