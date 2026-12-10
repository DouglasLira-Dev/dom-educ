package indexer

import (
	"testing"
	"time"
)

func TestExtrairEdicao_Cabecalho(t *testing.T) {
	linhas := []string{
		"RECIFE, TERÇA-FEIRA 08 DE DEZEMBRO DE 2026",
		"ANO LV - Nº 143",
		"Poder Executivo",
		"PREFEITO",
		"VICTOR MARQUES ALVES",
	}
	edicao, pendente := ExtrairEdicao(linhas)
	if edicao != 143 {
		t.Errorf("edicao: obtido %d, esperado 143", edicao)
	}
	if pendente {
		t.Errorf("pendente: obtido true, esperado false")
	}
}

func TestExtrairEdicao_CabecalhoComEspacos(t *testing.T) {
	// Formato de 2026: "ANO LV    -   Nº 141" (múltiplos espaços)
	linhas := []string{
		"RECIFE, QUINTA-FEIRA 03 DE DEZEMBRO DE 2026",
		"ANO LV    -   Nº 141",
		"PREFEITURA DO RECIFE",
	}
	edicao, pendente := ExtrairEdicao(linhas)
	if edicao != 141 {
		t.Errorf("edicao: obtido %d, esperado 141", edicao)
	}
	if pendente {
		t.Errorf("pendente: obtido true, esperado false")
	}
}

func TestExtrairEdicao_Rodape(t *testing.T) {
	linhas := []string{
		"Conteúdo qualquer sem cabeçalho",
		"",
		"Edição nº 143 - 08.12.2026",
	}
	edicao, pendente := ExtrairEdicao(linhas)
	if edicao != 143 {
		t.Errorf("edicao: obtido %d, esperado 143", edicao)
	}
	if pendente {
		t.Errorf("pendente: obtido true, esperado false")
	}
}

func TestExtrairEdicao_Conflito(t *testing.T) {
	linhas := []string{
		"RECIFE",
		"ANO LV - Nº 143",
		"",
		"Edição nº 144 - 08.12.2026",
	}
	edicao, pendente := ExtrairEdicao(linhas)
	if edicao != 143 {
		t.Errorf("conflito: cabeçalho deve vencer; obtido %d, esperado 143", edicao)
	}
	if pendente {
		t.Errorf("conflito: pendente deve ser false")
	}
}

func TestExtrairEdicao_Pendente(t *testing.T) {
	linhas := []string{
		"Recife, alguma data",
		"texto sem número de edição",
		"",
		"mais texto",
	}
	edicao, pendente := ExtrairEdicao(linhas)
	if edicao != 0 {
		t.Errorf("pendente: edicao deve ser 0, obtido %d", edicao)
	}
	if !pendente {
		t.Errorf("pendente: deve ser true quando não achar nada")
	}
}

func TestExtrairDataDoNome(t *testing.T) {
	casos := []struct {
		nome         string
		esperadoData string
		esperadoEd   int
		deveErr      bool
	}{
		// Com prefixo DOM_ (formato real)
		{"DOM_2001-01-01.txt", "2001-01-01", 0, false},
		{"DOM_2026-12-03.txt", "2026-12-03", 0, false},
		{"DOM_2026-12-03_ed141.txt", "2026-12-03", 141, false},
		{"data/DOM/2001/01_Janeiro/DOM_2001-01-01.txt", "2001-01-01", 0, false},

		// Sem prefixo (compatibilidade)
		{"2026-12-08.txt", "2026-12-08", 0, false},
		{"2026-12-08_ed143.txt", "2026-12-08", 143, false},

		// Erros
		{"DOM_2026-13-01.txt", "", 0, true},
		{"DOM_2026-02-30.txt", "", 0, true},
		{"arquivo_sem_data.txt", "", 0, true},
		{"DOM_2026-12-08.pdf", "", 0, true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			data, ed, err := ExtrairDataDoNome(c.nome)

			if c.deveErr {
				if err == nil {
					t.Errorf("esperava erro para %q, mas obteve data=%v ed=%d",
						c.nome, data, ed)
				}
				return
			}

			if err != nil {
				t.Fatalf("erro inesperado para %q: %v", c.nome, err)
			}
			if got := FormatarDataISO(data); got != c.esperadoData {
				t.Errorf("data: obtido %q, esperado %q", got, c.esperadoData)
			}
			if ed != c.esperadoEd {
				t.Errorf("edição: obtido %d, esperado %d", ed, c.esperadoEd)
			}
		})
	}
}

func TestExtrairDataDoNome_Componentes(t *testing.T) {
	data, _, err := ExtrairDataDoNome("DOM_2026-12-08.txt")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if data.Year() != 2026 || data.Month() != time.December || data.Day() != 8 {
		t.Errorf("componentes errados: %v", data)
	}
}
