package indexer

import (
	"strings"
	"testing"
)

// Amostra curta de 2002 (portarias encadeadas, sem assinatura).
const amostra2002 = "PORTARIA Nº 0206 DE 30 DE JANEIRO DE 2002\n" +
	"\n" +
	"O VICE-PREFEITO DO RECIFE, no exercício do cargo de Prefeito,\n" +
	"\n" +
	"R E S O L V E :\n" +
	"\n" +
	"Colocar à disposição a servidora MARIA JOSÉ, matrícula nº 21.239-4.\n" +
	"\n" +
	"PORTARIA Nº 0207 DE 30 DE JANEIRO DE 2002\n" +
	"\n" +
	"O VICE-PREFEITO DO RECIFE,\n" +
	"\n" +
	"R E S O L V E :\n" +
	"\n" +
	"Colocar à disposição a servidora HELENA, matrícula nº 54.434-0.\n"

// Amostra curta de 2026 (decreto com assinatura múltipla e anexo).
const amostra2026 = "DECRETO Nº 40.212 DE 02 DE DEZEMBRO DE 2026\n" +
	"Ementa: Abre Crédito Suplementar\n" +
	"\n" +
	"D E C R E T A\n" +
	"\n" +
	"Art. 1º Fica aberto o crédito de R$ 1.000,00.\n" +
	"Art. 2º Os recursos decorrerão de anulação.\n" +
	"\n" +
	"Recife, 2 de Dezembro de 2026.\n" +
	"\n" +
	"VICTOR MARQUES ALVES\n" +
	"Prefeito do Recife\n" +
	"\n" +
	"PEDRO JOSÉ DE ALBUQUERQUE PONTES\n" +
	"Procurador Geral do Município\n" +
	"\n" +
	"ANEXO I\n" +
	"EM R$\n" +
	"14 - SECRETARIA DE EDUCAÇÃO\n" +
	"TOTAL 1.000,00\n" +
	"\n" +
	"DECRETO Nº 40.213 DE 02 DE DEZEMBRO DE 2026\n" +
	"Ementa: Abre Crédito Suplementar\n"

func TestSegmentar_2002_DuasPortarias(t *testing.T) {
	doc := &Document{
		Caminho:       "DOM_2002-01-30.txt",
		TextoOriginal: amostra2002,
	}

	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(atos) != 2 {
		t.Fatalf("esperava 2 atos, obteve %d", len(atos))
	}

	if atos[0].Tipo != "portaria" {
		t.Errorf("atos[0].Tipo: %q, esperado portaria", atos[0].Tipo)
	}
	if atos[0].Numero != "0206" {
		t.Errorf("atos[0].Numero: %q, esperado 0206", atos[0].Numero)
	}
	if atos[0].DataAto != "2002-01-30" {
		t.Errorf("atos[0].DataAto: %q, esperado 2002-01-30", atos[0].DataAto)
	}

	if atos[1].Tipo != "portaria" || atos[1].Numero != "0207" {
		t.Errorf("atos[1]: tipo=%q numero=%q, esperado portaria/0207",
			atos[1].Tipo, atos[1].Numero)
	}

	// O texto de cada ato deve terminar antes do próximo início.
	if !strings.Contains(atos[0].Texto, "MARIA JOSÉ") {
		t.Errorf("atos[0] não contém o nome esperado")
	}
	if strings.Contains(atos[0].Texto, "HELENA") {
		t.Errorf("atos[0] contém o nome do próximo ato (delimitação errada)")
	}
	if !strings.Contains(atos[1].Texto, "HELENA") {
		t.Errorf("atos[1] não contém o nome esperado")
	}
}

func TestSegmentar_2026_ComAnexos(t *testing.T) {
	doc := &Document{
		Caminho:       "DOM_2026-12-03.txt",
		TextoOriginal: amostra2026,
	}

	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(atos) != 2 {
		t.Fatalf("esperava 2 atos, obteve %d", len(atos))
	}

	if atos[0].Tipo != "decreto" {
		t.Errorf("atos[0].Tipo: %q, esperado decreto", atos[0].Tipo)
	}
	if atos[0].Numero != "40.212" {
		t.Errorf("atos[0].Numero: %q, esperado 40.212", atos[0].Numero)
	}
	if atos[0].DataAto != "2026-12-02" {
		t.Errorf("atos[0].DataAto: %q, esperado 2026-12-02", atos[0].DataAto)
	}

	// O ANEXO I deve estar DENTRO do ato 40.212.
	if !strings.Contains(atos[0].Texto, "ANEXO I") {
		t.Errorf("atos[0] não contém ANEXO I — delimitação perdeu o anexo")
	}
	if !strings.Contains(atos[0].Texto, "VICTOR MARQUES ALVES") {
		t.Errorf("atos[0] não contém assinatura do prefeito")
	}

	// O ato 40.213 começa depois do TOTAL do ANEXO.
	if atos[1].Numero != "40.213" {
		t.Errorf("atos[1].Numero: %q, esperado 40.213", atos[1].Numero)
	}
}

func TestSegmentar_NoticiaAntesDeAtos(t *testing.T) {
	texto := "RECIFE, QUINTA-FEIRA 03 DE DEZEMBRO DE 2026\n" +
		"ANO LV - Nº 141\n" +
		"\n" +
		"A Prefeitura entregou a USF Tereza Ramos...\n" +
		"matéria jornalística longa com vários parágrafos.\n" +
		"\n" +
		"Poder Executivo\n" +
		"__________\n" +
		"Prefeito VICTOR MARQUES ALVES\n" +
		"\n" +
		"DECRETO Nº 40.212 DE 02 DE DEZEMBRO DE 2026\n" +
		"Ementa: Abre Crédito\n" +
		"\n" +
		"D E C R E T A\n" +
		"Art. 1º ...\n"

	doc := &Document{Caminho: "DOM_2026-12-03.txt", TextoOriginal: texto}

	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(atos) != 2 {
		t.Fatalf("esperava 2 atos (noticia + decreto), obteve %d", len(atos))
	}

	if atos[0].Tipo != "noticia" {
		t.Errorf("atos[0].Tipo: %q, esperado noticia", atos[0].Tipo)
	}
	if !strings.Contains(atos[0].Texto, "USF Tereza Ramos") {
		t.Errorf("notícia não contém o conteúdo esperado")
	}
	if strings.Contains(atos[0].Texto, "DECRETO Nº 40.212") {
		t.Errorf("notícia incluiu o decreto (delimitação errada)")
	}

	if atos[1].Tipo != "decreto" {
		t.Errorf("atos[1].Tipo: %q, esperado decreto", atos[1].Tipo)
	}
}

func TestSegmentar_ArquivoSoNoticia(t *testing.T) {
	// Arquivo que só tem notícia, sem ato oficial (improvável, mas possível
	// em suplementos especiais).
	texto := "RECIFE, QUINTA-FEIRA 03 DE DEZEMBRO DE 2026\n" +
		"ANO LV - Nº 141\n" +
		"\n" +
		"Reportagem especial sobre o Recife Antigo.\n" +
		"Vários parágrafos de texto jornalístico.\n" +
		"Sem nenhum decreto ou portaria.\n"

	doc := &Document{Caminho: "DOM_2026-12-03.txt", TextoOriginal: texto}

	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(atos) != 1 {
		t.Fatalf("esperava 1 ato, obteve %d", len(atos))
	}
	if atos[0].Tipo != "noticia" {
		t.Errorf("atos[0].Tipo: %q, esperado noticia", atos[0].Tipo)
	}
}

func TestSegmentar_ArquivoVazio(t *testing.T) {
	doc := &Document{Caminho: "DOM_2026-12-03.txt", TextoOriginal: ""}
	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(atos) != 0 {
		t.Errorf("esperava 0 atos, obteve %d", len(atos))
	}
}

func TestSegmentar_Blacklist(t *testing.T) {
	// "Secretaria de ..." e "Poder Executivo" NÃO devem ser início de ato.
	texto := "Secretaria de Administração\n" +
		"__________\n" +
		"Secretária MAÍRA RUFINO FISCHER\n" +
		"\n" +
		"PORTARIA Nº 2593, DE 02 DE DEZEMBRO DE 2026\n" +
		"R E S O L V E :\n" +
		"Cancelar o horário especial.\n"

	doc := &Document{Caminho: "DOM_2026-12-03.txt", TextoOriginal: texto}

	atos, err := Segmentar(doc)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	// Deve ter 2 atos: notícia (cabeçalho da secretaria) + portaria.
	// Ou 1 ato (só a portaria, se o prefixo for vazio).
	// O importante é NÃO ter um ato do tipo "secretaria".
	for _, ato := range atos {
		if ato.Tipo == "secretaria" || ato.Tipo == "secao" {
			t.Errorf("blacklist falhou: ato com tipo %q", ato.Tipo)
		}
	}

	// Deve existir pelo menos uma portaria.
	temPortaria := false
	for _, ato := range atos {
		if ato.Tipo == "portaria" {
			temPortaria = true
			if ato.Numero != "2593" {
				t.Errorf("portaria numero: %q, esperado 2593", ato.Numero)
			}
		}
	}
	if !temPortaria {
		t.Errorf("nenhuma portaria detectada")
	}
}
