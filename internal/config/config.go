// Package config centraliza o carregamento de configurações do dom-educ.
//
// A configuração pode vir de três fontes, com prioridade decrescente:
//  1. Flags de linha de comando
//  2. Variáveis de ambiente (DOM_DATA_DIR, DOM_DB, DOM_PORT)
//  3. Valores padrão (definidos em Default())
package config

import (
	"flag"
	"fmt"
	"os"
)

// AppVersion identifica a versão atual do binário.
// Segue SemVer: MAJOR.MINOR.PATCH. O sufixo "-faseN" indica o estágio
// de desenvolvimento (será removido na primeira release estável).
const AppVersion = "0.1.0-fase1"

// Config agrupa todos os parâmetros de execução do programa.
type Config struct {
	// DataDir é a pasta onde ficam os arquivos .txt do DOM.
	DataDir string
	// DBPath é o caminho do arquivo SQLite.
	DBPath string
	// Port é a porta HTTP (usada a partir da Fase 2).
	Port int
	// MaxParallelIndexers é o número de goroutines de indexação paralela.
	MaxParallelIndexers int
	// IndexMode indica se o programa deve rodar a indexação e sair.
	IndexMode bool
	// Version indica se o programa deve apenas imprimir a versão e sair.
	Version bool
}

// Default retorna uma Config com todos os valores padrão.
func Default() Config {
	return Config{
		DataDir:             "./data/DOM",
		DBPath:              "./data/dom.db",
		Port:                8080,
		MaxParallelIndexers: 4,
		IndexMode:           false,
		Version:             false,
	}
}

// Load parseia as flags de linha de comando, aplica variáveis de ambiente
// e retorna a Config final. Erros de flag (ex.: tipo inválido) causam exit(2).
func Load() Config {
	cfg := Default()

	// Flags de linha de comando — sobrescrevem tudo.
	flag.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "pasta com os arquivos .txt do DOM")
	flag.StringVar(&cfg.DBPath, "db", cfg.DBPath, "caminho do banco SQLite")
	flag.IntVar(&cfg.Port, "port", cfg.Port, "porta HTTP (a partir da Fase 2)")
	flag.BoolVar(&cfg.IndexMode, "index", cfg.IndexMode, "roda a indexação e sai")
	flag.BoolVar(&cfg.Version, "version", cfg.Version, "mostra a versão e sai")
	flag.Parse()

	// Variáveis de ambiente — só aplicam se a flag correspondente
	// não foi passada (flag tem prioridade sobre env var).
	// NOTA: o nome "padrao" (em vez de "defaults") é proposital — "default"
	// é palavra reservada do Go (usada em switch) e não pode ser identificador.
	padrao := Default()

	if cfg.DataDir == padrao.DataDir {
		if v := os.Getenv("DOM_DATA_DIR"); v != "" {
			cfg.DataDir = v
		}
	}
	if cfg.DBPath == padrao.DBPath {
		if v := os.Getenv("DOM_DB"); v != "" {
			cfg.DBPath = v
		}
	}
	if cfg.Port == padrao.Port {
		if v := os.Getenv("DOM_PORT"); v != "" {
			var p int
			if _, err := fmt.Sscanf(v, "%d", &p); err == nil && p > 0 && p < 65536 {
				cfg.Port = p
			}
		}
	}

	return cfg
}

// String devolve uma representação legível da config (para logs).
func (c Config) String() string {
	return fmt.Sprintf(
		"Config{DataDir=%q DBPath=%q Port=%d MaxParallelIndexers=%d IndexMode=%v}",
		c.DataDir, c.DBPath, c.Port, c.MaxParallelIndexers, c.IndexMode,
	)
}