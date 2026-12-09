// Command dom-educ é o ponto de entrada do programa.
//
// Modos de operação:
//	- --version : imprime a versão e sai
// 	- --index	: roda a indexação da pasta de .txt e sai
// 	- (nenhum)	: a partir da Fase 2, sobe o servidor HTTP; na Fase 1,
//				  imprime aviso e sai
package main

import (
	"fmt"
	"os"

	"github.com/DouglasLira-Dev/dom-educ/internal/config"
)

func main() {
	cfg := config.Load()

	if cfg.Version {
			fmt.Printf("dom-educ %s\n", config.AppVersion)
			return
	}

	fmt.Printf("dom-educ %s\n", config.AppVersion)
	fmt.Println("Configuração carregada:", cfg)

	if cfg.IndexMode {
			fmt.Println("-> Modo indexação: a lógica será implementada (em breve).")
			fmt.Println("	(Neste bloco, apenas validamos que a flag e a config funcionam.)")
			return
	}

	// modo servidor: ainda não implementado na Fase 1.
	fmt.Fprintln(os.Stderr, "modo servidor ainda não implementado (em breve)")
	os.Exit(1)
}