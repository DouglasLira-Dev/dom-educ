package indexer

import (
	"strings"
	"testing"
)

const amostraDOM = "RECIFE, TERÇA-FEIRA 08 DE DEZEMBRO DE 2026\r\n" +
	"ANO LV - Nº 143\r\n" +
	"Poder Executivo\r\n" +
	"PREFEITO\r\n" +
	"VICTOR MARQUES ALVES\r\n" +
	"\r\n" +
	"DECRETO Nº 40.225 DE 07 DE DEZEMBRO DE 2026\r\n" +
	"O PREFEITO DO RECIFE, no uso de suas atribuições legais,\r\n" +
	"considerando a necessidade de Gover\u00AD\r\nno digital e a\r\n" +
	"modernização da ges-\r\ntão pública municipal,\r\n" +
	"\r\n" +
	"DECRETA:\r\n" +
	"Art. 1º Fica criado o Programa Municipal de Governo Digital.\r\n" +
	"Art. 2º Este decreto entra em vigor na data de sua publicação.\r\n" +
	"\r\n" +
	"VICTOR MARQUES ALVES\r\n" +
	"Prefeito do Recife\r\n"

func TestParseDocumento_Completo(t *testing.T) {
	doc, err := ParseDocumento("DOM_2026-12-08.txt", []byte(amostraDOM))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if doc.DataPublicacao != "2026-12-08" {
		t.Errorf("DataPublicacao: %q, esperado 2026-12-08", doc.DataPublicacao)
	}
	if doc.Edicao != 143 {
		t.Errorf("Edicao: %d, esperado 143", doc.Edicao)
	}
	if doc.EdicaoPendente {
		t.Errorf("EdicaoPendente: false esperado")
	}
	if len(doc.HashArquivo) != 64 {
		t.Errorf("HashArquivo: esperado 64 chars, obtido %d", len(doc.HashArquivo))
	}
	if strings.Contains(doc.TextoOriginal, "\u00AD") {
		t.Errorf("TextoOriginal ainda contém soft hyphen")
	}
	if !strings.Contains(doc.TextoOriginal, "Governo digital") {
		t.Errorf("TextoOriginal não contém 'Governo digital' — hifenização falhou")
	}
	if !strings.Contains(doc.TextoOriginal, "gestão pública") {
		t.Errorf("TextoOriginal não contém 'gestão pública' — hifenização falhou")
	}
	if strings.Contains(doc.TextoOriginal, "\r") {
		t.Errorf("TextoOriginal ainda contém \\r")
	}
}

func TestParseDocumento_SemPrefixo(t *testing.T) {
	// Compatibilidade: arquivo sem DOM_ também funciona.
	raw := "RECIFE\r\nSem cabeçalho de edição\r\n"
	doc, err := ParseDocumento("2026-12-08_ed143.txt", []byte(raw))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if doc.Edicao != 143 {
		t.Errorf("Edicao: %d, esperado 143 (vem do nome)", doc.Edicao)
	}
	if doc.EdicaoPendente {
		t.Errorf("EdicaoPendente: false esperado")
	}
}

func TestParseDocumento_Pendente(t *testing.T) {
	raw := "Texto sem nenhum número de edição\r\n"
	doc, err := ParseDocumento("DOM_2026-12-08.txt", []byte(raw))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if doc.Edicao != 0 {
		t.Errorf("Edicao: %d, esperado 0", doc.Edicao)
	}
	if !doc.EdicaoPendente {
		t.Errorf("EdicaoPendente: true esperado")
	}
}

func TestParseDocumento_Erros(t *testing.T) {
	casos := []struct {
		nome    string
		caminho string
		raw     []byte
		deveErr bool
	}{
		{"nome inválido", "arquivo.txt", []byte("conteúdo"), true},
		{"extensão errada", "DOM_2026-12-08.pdf", []byte("conteúdo"), true},
		{"conteúdo vazio", "DOM_2026-12-08.txt", []byte{}, true},
		{"data inválida", "DOM_2026-13-01.txt", []byte("conteúdo"), true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := ParseDocumento(c.caminho, c.raw)
			if c.deveErr && err == nil {
				t.Errorf("esperava erro para %q, mas não veio", c.nome)
			}
			if !c.deveErr && err != nil {
				t.Errorf("erro inesperado para %q: %v", c.nome, err)
			}
		})
	}
}

func TestParseDocumento_IdempotenteHash(t *testing.T) {
	raw1 := []byte("conteúdo A")
	raw2 := []byte("conteúdo A")
	raw3 := []byte("conteúdo B")

	doc1, _ := ParseDocumento("DOM_2026-12-08.txt", raw1)
	doc2, _ := ParseDocumento("DOM_2026-12-08.txt", raw2)
	doc3, _ := ParseDocumento("DOM_2026-12-08.txt", raw3)

	if doc1.HashArquivo != doc2.HashArquivo {
		t.Errorf("hash deveria ser igual para conteúdos iguais")
	}
	if doc1.HashArquivo == doc3.HashArquivo {
		t.Errorf("hash deveria diferir para conteúdos diferentes")
	}
}
