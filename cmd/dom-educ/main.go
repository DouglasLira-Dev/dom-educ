// Command dom-educ é o ponto de entrada do programa.
//
// Modos de operação:
//   - --version : imprime a versão e sai
//   - --index   : abre o banco, aplica o schema e sai (a indexação
//                 propriamente dita chega no Bloco 1.4)
//   - (nenhum)  : abre o banco e informa que o modo servidor chega na Fase 2
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/DouglasLira-Dev/dom-educ/internal/config"
	"github.com/DouglasLira-Dev/dom-educ/internal/store"
)

func main() {
	log.SetFlags(0) // sem prefixo de data/hora; queremos saída limpa
	cfg := config.Load()

	if cfg.Version {
		fmt.Printf("dom-educ %s\n", config.AppVersion)
		return
	}

	fmt.Printf("dom-educ %s\n", config.AppVersion)
	fmt.Println("Configuração carregada:", cfg)

	// Abre o banco (cria se não existir) e aplica migrations.
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("erro ao abrir banco em %s: %v", cfg.DBPath, err)
	}
	defer func() {
		if cerr := db.Close(); cerr != nil {
			log.Printf("aviso: erro ao fechar banco: %v", cerr)
		}
	}()

	if err := db.Migrate(); err != nil {
		log.Fatalf("erro ao aplicar schema: %v", err)
	}

	if cfg.IndexMode {
		// Bloco 1.2: só valida que o banco abre e o schema aplica.
		// Bloco 1.4: chama o indexer de fato.
		n, err := db.Count()
		if err != nil {
			log.Fatalf("erro ao contar documentos: %v", err)
		}
		fmt.Printf("Banco pronto em %s (schema v%d, %d documentos indexados).\n",
			cfg.DBPath, store.SchemaVersion, n)
		fmt.Println("→ A indexação propriamente dita será implementada no Bloco 1.4.")
		return
	}

	// Modo servidor: ainda não implementado na Fase 1.
	fmt.Fprintln(os.Stderr, "modo servidor ainda não implementado (a partir da Fase 2)")
	os.Exit(1)
}