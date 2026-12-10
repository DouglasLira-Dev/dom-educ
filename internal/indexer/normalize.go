// Package indexer contém a lógica de leitura, normalização e segmentação
// dos arquivos .txt do DOM (Diário Oficial do Município do Recife).
//
// O fluxo é:
//  1. scanner.go    — varre a pasta e decide o que indexar
//  2. parser.go     — orquestra: lê arquivo, extrai data, chama os demais
//  3. normalize.go  — corrige hifenização de PDF e normaliza espaços
//  4. edition.go    — extrai o número da edição do cabeçalho/rodapé
//  5. segmenter.go  — divide o texto em atos (decreto, portaria, etc.)
package indexer

import (
	"regexp"
	"strings"
)

// Regex pré-compiladas no nível do pacote.
//
// Compilar regex é caro; fazer isso uma vez por processo (em vez de a cada
// chamada de Normalizar) economiza CPU em indexações grandes (milhares de
// arquivos, cada um com dezenas de KB).
var (
	// Hifenização de PDF com soft hyphen (U+00AD) seguido de quebra de linha.
	// Exemplo: "Gover\u00AD\nno" → "Governo"
	// O \s* permite espaços/quebras entre o soft hyphen e a próxima letra.
	reSoftHyphenBreak = regexp.MustCompile(`\x{00AD}\s*\n\s*`)

	// Hifenização de PDF com hífen comum seguido de quebra de linha e
	// letra minúscula (ou acentuada). Exemplo: "investi-\nmentos" → "investimentos"
	// O [a-z...] garante que só juntamos quando a próxima linha começa
	// com minúscula — evita juntar "Brasil-\nDECRETO" (improvável, mas seguro).
	reHyphenBreakLower = regexp.MustCompile(`[-]\s*\n\s*([a-záéíóúâêôãõç])`)

	// Normalização de CRLF (Windows) para LF. Os .txt do DOM podem vir de
	// qualquer sistema; uniformizar simplifica todos os regex seguintes.
	reCRLF = regexp.MustCompile(`\r\n?`)

	// Espaços múltiplos (incluindo tabs) colapsados em um espaço.
	// NÃO inclui \n, para preservar parágrafos.
	reMultiSpace = regexp.MustCompile(`[ \t]+`)

	// Três ou mais quebras de linha colapsadas em exatamente duas.
	// Isso preserva separadores de parágrafo/ato (linha em branco dupla)
	// sem deixar buracos enormes no texto.
	reMultiNewline = regexp.MustCompile(`\n{3,}`)
)

// Normalizar recebe o texto bruto de um arquivo .txt do DOM e devolve duas
// versões:
//
//   - original: texto fiel para exibição (leitor da Fase 3). Só corrige
//     hifenização de PDF e normaliza CRLF→LF. Preserva acentos, pontuação,
//     espaços internos e quebras de linha como vieram.
//
//   - normalizado: texto para indexação no FTS5. É o original com espaços
//     múltiplos colapsados e quebras triplas reduzidas a duplas. Não remove
//     acentos (o FTS5 já faz isso via tokenize='unicode61 remove_diacritics 2').
//
// Por que duas versões:
//   - O leitor precisa mostrar o texto como o usuário o vê no PDF original
//     (com acentos, pontuação, layout). Se usarmos o normalizado, perdemos
//     fidelidade visual.
//   - O FTS5 precisa de texto consistente para tokenizar. Espaços múltiplos
//     e quebras triplas não afetam a busca, mas ocupam espaço no índice e
//     podem gerar snippets feios ("   Governo   " em vez de "Governo").
func Normalizar(raw string) (original, normalizado string) {
	// 1. Uniformiza quebras de linha (CRLF → LF) e hífen de PDF.
	//    Isso é o mínimo para qualquer uso (exibição ou indexação).
	original = JuntarHifenizacao(raw)

	// 2. Colapsa espaços/tabs múltiplos e quebras triplas.
	//    Aplicado só no normalizado — o original mantém a formatação.
	normalizado = reMultiSpace.ReplaceAllString(original, " ")
	normalizado = reMultiNewline.ReplaceAllString(normalizado, "\n\n")
	normalizado = strings.TrimSpace(normalizado)

	return original, normalizado
}

// JuntarHifenizacao corrige palavras quebradas pela hifenização de PDF,
// que insere soft hyphen (U+00AD) ou hífen comum no fim da linha quando
// uma palavra longa não cabe. Exemplos reais do DOM:
//
//	"Gover\u00AD\nno"        → "Governo"
//	"investi-\nmentos"       → "investimentos"
//	"habita-\nção"           → "habitação"
//	"ges-\ntão"              → "gestão"
//
// Também normaliza CRLF → LF no caminho, porque os .txt podem vir de
// qualquer sistema operacional.
//
// Exportada (J maiúsculo) para ser testável diretamente em normalize_test.go,
// sem precisar passar pelo Normalizar completo.
func JuntarHifenizacao(s string) string {
	// 1. CRLF → LF. Feito antes de qualquer regex de \n, para não precisar
	//    tratar \r em cada padrão.
	s = reCRLF.ReplaceAllString(s, "\n")

	// 2. Soft hyphen (U+00AD) + quebra de linha → concatena sem separador.
	//    Soft hyphen é o caso mais comum em PDFs — é invisível no texto mas
	//    quebra o token no FTS.
	s = reSoftHyphenBreak.ReplaceAllString(s, "")

	// 3. Hífen comum + quebra de linha + minúscula → concatena sem hífen.
	//    O grupo de captura ($1) preserva a letra minúscula que iniciava
	//    a próxima linha.
	s = reHyphenBreakLower.ReplaceAllString(s, "$1")

	return s
}
