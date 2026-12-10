package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// Ato representa um bloco segmentado de um documento
// (decreto, portaria, extrato, etc.).
type Ato struct {
	ID           int64
	DocumentID   int64
	Tipo         string // "decreto", "portaria", "extrato", ...
	Numero       sql.NullString
	DataAto      sql.NullString // ISO YYYY-MM-DD
	OffsetInicio int64
	OffsetFim    int64
	Texto        string
}

// ErrAtoNaoEncontrado é retornado quando GetByID não acha nada.
var ErrAtoNaoEncontrado = errors.New("ato não encontrado")

// InsertAtos substitui todos os atos de um documento.
// É idempotente: reindexar o mesmo arquivo não duplica atos, apenas
// apaga os antigos e insere os novos.
//
// Faz tudo em transação para que uma falha no meio não deixe o documento
// sem atos (o que confundiria a Fase 3).
func (db *DB) InsertAtos(docID int64, atos []Ato) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("store.InsertAtos: Begin: %w", err)
	}
	defer tx.Rollback() // no-op se Commit foi chamado

	// Apaga atos antigos do documento. ON DELETE CASCADE em clippings
	// não é acionado porque clippings.ato_id usa SET NULL — o recorte
	// continua existindo, só perde a referência ao ato.
	if _, err := tx.Exec(`DELETE FROM atos WHERE document_id=?`, docID); err != nil {
		return fmt.Errorf("store.InsertAtos: DELETE antigos: %w", err)
	}

	// Insere os novos.
	stmt, err := tx.Prepare(`
		INSERT INTO atos
			(document_id, tipo, numero, data_ato, offset_inicio, offset_fim, texto)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("store.InsertAtos: Prepare: %w", err)
	}
	defer stmt.Close()

	for i, ato := range atos {
		if _, err := stmt.Exec(
			docID, ato.Tipo, ato.Numero, ato.DataAto,
			ato.OffsetInicio, ato.OffsetFim, ato.Texto,
		); err != nil {
			return fmt.Errorf("store.InsertAtos: INSERT ato %d (%s): %w", i, ato.Tipo, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store.InsertAtos: Commit: %w", err)
	}
	return nil
}

// ListByDocument retorna todos os atos de um documento, ordenados
// pela posição no texto original.
func (db *DB) ListByDocument(docID int64) ([]Ato, error) {
	rows, err := db.Query(`
		SELECT id, document_id, tipo, numero, data_ato, offset_inicio, offset_fim, texto
		FROM atos
		WHERE document_id=?
		ORDER BY offset_inicio`, docID)
	if err != nil {
		return nil, fmt.Errorf("store.ListByDocument: %w", err)
	}
	defer rows.Close()

	var atos []Ato
	for rows.Next() {
		ato := Ato{}
		if err := rows.Scan(
			&ato.ID, &ato.DocumentID, &ato.Tipo, &ato.Numero, &ato.DataAto,
			&ato.OffsetInicio, &ato.OffsetFim, &ato.Texto,
		); err != nil {
			return nil, fmt.Errorf("store.ListByDocument: scan: %w", err)
		}
		atos = append(atos, ato)
	}
	return atos, rows.Err()
}

// GetByID retorna um ato específico (usado pelo "Adicionar este ato" da Fase 3).
func (db *DB) GetByID(id int64) (*Ato, error) {
	ato := &Ato{}
	err := db.QueryRow(`
		SELECT id, document_id, tipo, numero, data_ato, offset_inicio, offset_fim, texto
		FROM atos
		WHERE id=?`, id,
	).Scan(
		&ato.ID, &ato.DocumentID, &ato.Tipo, &ato.Numero, &ato.DataAto,
		&ato.OffsetInicio, &ato.OffsetFim, &ato.Texto,
	)
	if err == sql.ErrNoRows {
		return nil, ErrAtoNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetByID: %w", err)
	}
	return ato, nil
}