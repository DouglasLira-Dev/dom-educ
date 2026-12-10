// Package store encapsula toda a persistência do dom-educ em SQLite.
//
// O driver usado é modernc.org/sqlite (puro Go, sem CGO), o que garante
// portabilidade do binário entre plataformas sem dependências externas.
package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// schemaSQL é o schema embutido no binário via go:embed.
//
//go:embed schema.sql
var schemaSQL string

// SchemaVersion identifica a versão atual do schema.
const SchemaVersion = 1

// DB envolve *sql.DB com helpers específicos do dom-educ.
type DB struct {
	*sql.DB
	caminho string
}

// Open abre (ou cria) o banco SQLite em dbPath e aplica as pragmas.
// Se a pasta pai não existir, cria automaticamente.
func Open(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("store.Open: criando pasta %s: %w", dir, err)
		}
	}

	dsn := fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)",
		dbPath,
	)

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store.Open: sql.Open: %w", err)
	}

	sqlDB.SetMaxOpenConns(4)
	sqlDB.SetMaxIdleConns(4)
	sqlDB.SetConnMaxLifetime(0)

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("store.Open: ping: %w", err)
	}

	return &DB{DB: sqlDB, caminho: dbPath}, nil
}

// Caminho devolve o caminho do arquivo do banco.
func (db *DB) Caminho() string {
	return db.caminho
}

// Migrate aplica o schema se o banco estiver vazio ou desatualizado.
// Executa cada statement separadamente para isolar falhas.
func (db *DB) Migrate() error {
	versaoAtual, existe, err := db.versaoAtual()
	if err != nil {
		return fmt.Errorf("store.Migrate: lendo schema_version: %w", err)
	}

	if !existe {
		if err := db.executarSchema(); err != nil {
			return fmt.Errorf("store.Migrate: aplicando schema inicial: %w", err)
		}
		log.Printf("store: banco criado em %s (schema versão %d)", db.caminho, SchemaVersion)
		return nil
	}

	if versaoAtual == SchemaVersion {
		return nil
	}

	if versaoAtual > SchemaVersion {
		return fmt.Errorf(
			"store.Migrate: banco na versão %d, binário suporta até %d (binário desatualizado?)",
			versaoAtual, SchemaVersion,
		)
	}

	return fmt.Errorf(
		"store.Migrate: migration de %d para %d não implementada",
		versaoAtual, SchemaVersion,
	)
}

// executarSchema divide o schema.sql em statements e executa um por um.
// Ignora comentários de linha (--) e linhas em branco.
func (db *DB) executarSchema() error {
	statements := splitSQLStatements(schemaSQL)

	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			preview := stmt
			if len(preview) > 80 {
				preview = preview[:80] + "..."
			}
			return fmt.Errorf("statement %d falhou (%q): %w", i+1, preview, err)
		}
	}
	return nil
}

// splitSQLStatements divide um script SQL em statements individuais.
// Remove comentários de linha (--) antes de dividir.
func splitSQLStatements(script string) []string {
	var out []string
	var sb strings.Builder

	lines := strings.Split(script, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	parts := strings.Split(sb.String(), ";")
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// versaoAtual lê o valor de schema_version.
func (db *DB) versaoAtual() (int, bool, error) {
	var nomeTabela string
	err := db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type='table' AND name='schema_version'`,
	).Scan(&nomeTabela)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	var versao int
	err = db.QueryRow(`SELECT versao FROM schema_version LIMIT 1`).Scan(&versao)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	return versao, true, nil
}

// Close fecha a conexão e faz checkpoint do WAL.
func (db *DB) Close() error {
	if db.DB == nil {
		return nil
	}
	if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		log.Printf("store.Close: checkpoint WAL: %v (ignorado)", err)
	}
	return db.DB.Close()
}

// TimestampNow devolve o timestamp ISO 8601 atual (UTC).
func TimestampNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}