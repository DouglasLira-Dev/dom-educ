package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// Document representa um arquivo .txt do DOM já indexado.
type Document struct {
	ID               int64
	Caminho          string
	HashArquivo      string
	DataPublicacao   string // ISO YYYY-MM-DD
	Edicao           sql.NullInt64
	EdicaoPendente   bool
	TextoOriginal    string
	TextoNormalizado string
	IndexadoEm       string // ISO 8601
}

// ErrDocumentoNaoEncontrado é retornado quando GetByCaminho não acha nada.
var ErrDocumentoNaoEncontrado = errors.New("documento não encontrado")

// UpsertDocument insere um novo documento ou substitui o existente
// (mesmo caminho). Retorna o ID do documento.
//
// Como funciona o upsert:
//  1. Tenta UPDATE por caminho. Se linhas afetadas == 1, retorna o ID.
//  2. Se 0, faz INSERT e recupera o ID via LastInsertId().
//  3. Em ambos os casos, sincroniza o índice FTS com o novo texto.
//
// Chamamos a sincronização FTS manualmente (em vez de triggers) porque
// controlamos o fluxo e sabemos quando o texto mudou.
func (db *DB) UpsertDocument(doc Document) (int64, error) {
	pendente := 0
	if doc.EdicaoPendente {
		pendente = 1
	}

	// Tenta UPDATE primeiro.
	res, err := db.Exec(`
		UPDATE documents
		SET hash_arquivo=?, data_publicacao=?, edicao=?, edicao_pendente=?,
		    texto_original=?, texto_normalizado=?, indexado_em=?
		WHERE caminho=?`,
		doc.HashArquivo, doc.DataPublicacao, doc.Edicao, pendente,
		doc.TextoOriginal, doc.TextoNormalizado, doc.IndexadoEm,
		doc.Caminho,
	)
	if err != nil {
		return 0, fmt.Errorf("store.UpsertDocument: UPDATE: %w", err)
	}

	linhas, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store.UpsertDocument: RowsAffected: %w", err)
	}

	if linhas > 0 {
		// Documento já existia — pega o ID e sincroniza FTS.
		var id int64
		err = db.QueryRow(`SELECT id FROM documents WHERE caminho=?`, doc.Caminho).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("store.UpsertDocument: SELECT id: %w", err)
		}
		if err := db.sincronizarFTS(id, doc.TextoNormalizado); err != nil {
			return id, err
		}
		return id, nil
	}

	// INSERT — documento novo.
	res, err = db.Exec(`
		INSERT INTO documents
			(caminho, hash_arquivo, data_publicacao, edicao, edicao_pendente,
			 texto_original, texto_normalizado, indexado_em)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.Caminho, doc.HashArquivo, doc.DataPublicacao, doc.Edicao, pendente,
		doc.TextoOriginal, doc.TextoNormalizado, doc.IndexadoEm,
	)
	if err != nil {
		return 0, fmt.Errorf("store.UpsertDocument: INSERT: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store.UpsertDocument: LastInsertId: %w", err)
	}

	// Documento novo: FTS vazio é sincronizado agora.
	if err := db.sincronizarFTS(id, doc.TextoNormalizado); err != nil {
		return id, err
	}

	return id, nil
}

// sincronizarFTS mantém a tabela documents_fts em sincronia com o texto
// do documento. Usamos a operação especial 'delete' do FTS5 para remover
// qualquer entrada anterior, depois inserimos o novo conteúdo.
func (db *DB) sincronizarFTS(docID int64, textoNormalizado string) error {
	// Remove qualquer entrada anterior (idempotente se não existir).
	if _, err := db.Exec(`DELETE FROM documents_fts WHERE rowid = ?`, docID); err != nil {
		return fmt.Errorf("store.sincronizarFTS: DELETE: %w", err)
	}

	if _, err := db.Exec(
		`INSERT INTO documents_fts(rowid, texto_normalizado) VALUES (?, ?)`,
		docID, textoNormalizado,
	); err != nil {
		return fmt.Errorf("store.sincronizarFTS: INSERT: %w", err)
	}

	return nil
}

// GetByCaminho busca um documento pelo caminho exato.
// Retorna ErrDocumentoNaoEncontrado se não existir (para o scanner diferenciar
// "novo" de "já indexado com mesmo hash").
func (db *DB) GetByCaminho(caminho string) (*Document, error) {
	doc := &Document{}
	var pendente int
	err := db.QueryRow(`
		SELECT id, caminho, hash_arquivo, data_publicacao, edicao, edicao_pendente,
		       texto_original, texto_normalizado, indexado_em
		FROM documents
		WHERE caminho=?`, caminho,
	).Scan(
		&doc.ID, &doc.Caminho, &doc.HashArquivo, &doc.DataPublicacao,
		&doc.Edicao, &pendente, &doc.TextoOriginal, &doc.TextoNormalizado,
		&doc.IndexadoEm,
	)
	if err == sql.ErrNoRows {
		return nil, ErrDocumentoNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetByCaminho: %w", err)
	}
	doc.EdicaoPendente = pendente == 1
	return doc, nil
}

// Count retorna o total de documentos indexados.
func (db *DB) Count() (int, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM documents`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store.Count: %w", err)
	}
	return n, nil
}

// ListAll retorna todos os documentos (ordem de data decrescente).
// Usado pela Fase 2 (lista inicial sem busca).
func (db *DB) ListAll() ([]Document, error) {
	rows, err := db.Query(`
		SELECT id, caminho, hash_arquivo, data_publicacao, edicao, edicao_pendente,
		       texto_original, texto_normalizado, indexado_em
		FROM documents
		ORDER BY data_publicacao DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("store.ListAll: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		doc := Document{}
		var pendente int
		if err := rows.Scan(
			&doc.ID, &doc.Caminho, &doc.HashArquivo, &doc.DataPublicacao,
			&doc.Edicao, &pendente, &doc.TextoOriginal, &doc.TextoNormalizado,
			&doc.IndexadoEm,
		); err != nil {
			return nil, fmt.Errorf("store.ListAll: scan: %w", err)
		}
		doc.EdicaoPendente = pendente == 1
		docs = append(docs, doc)
	}
	return docs, rows.Err()
}

// MarcarEdicao atualiza a edição de um documento e limpa edicao_pendente.
// Chamado pelo botão ✏️ da Fase 3.
func (db *DB) MarcarEdicao(docID int64, edicao int) error {
	res, err := db.Exec(
		`UPDATE documents SET edicao=?, edicao_pendente=0 WHERE id=?`,
		edicao, docID,
	)
	if err != nil {
		return fmt.Errorf("store.MarcarEdicao: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store.MarcarEdicao: RowsAffected: %w", err)
	}
	if n == 0 {
		return ErrDocumentoNaoEncontrado
	}
	return nil
}