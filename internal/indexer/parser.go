package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Document é o resultado do parse de um arquivo .txt do DOM.
// É o "documento pronto para indexação": metadados extraídos + texto
// normalizado + hash. NÃO inclui atos — a segmentação é feita depois.
type Document struct {
	// Caminho absoluto ou relativo do .txt de origem.
	Caminho string

	// DataPublicacao no formato ISO YYYY-MM-DD, extraída do nome do arquivo.
	DataPublicacao string

	// Edicao do DOM (ex.: 143). 0 quando não foi possível extrair.
	Edicao int

	// EdicaoPendente=true quando a edição não pôde ser extraída
	// (nem do nome, nem do cabeçalho, nem do rodapé). O card da Fase 2
	// mostra ✏️ para o usuário corrigir manualmente.
	EdicaoPendente bool

	// TextoOriginal é o texto fiel para exibição (só com hifenização
	// de PDF corrigida e CRLF→LF).
	TextoOriginal string

	// TextoNormalizado é o texto para o FTS5 (espaços colapsados,
	// quebras triplas reduzidas). O FTS5 tokeniza e ignora acentos.
	TextoNormalizado string

	// HashArquivo é o SHA-256 do conteúdo bruto, em hex. Usado pelo
	// scanner para decidir se o arquivo mudou desde a última indexação.
	HashArquivo string
}

// ParseDocumento lê o conteúdo bruto de um .txt e devolve o Document
// pronto para indexação, sem tocar em banco e sem segmentar atos.
//
// Fluxo:
//  1. Extrai data (e edição opcional) do nome do arquivo.
//  2. Normaliza o texto (hifenização de PDF + espaços).
//  3. Extrai edição do cabeçalho/rodapé, se o nome não trouxe.
//  4. Calcula SHA-256 do raw.
//
// Erros:
//   - Nome de arquivo fora do padrão YYYY-MM-DD[_edNNN].txt
//   - Conteúdo vazio (defensivo — evita indexar arquivos em branco)
func ParseDocumento(caminho string, raw []byte) (*Document, error) {
	// 1. Data (e edição opcional) do nome.
	data, edicaoDoNome, err := ExtrairDataDoNome(caminho)
	if err != nil {
		return nil, fmt.Errorf("ParseDocumento: %w", err)
	}

	if len(raw) == 0 {
		return nil, fmt.Errorf("ParseDocumento: arquivo vazio: %s", caminho)
	}

	// 2. Normaliza o texto bruto.
	original, normalizado := Normalizar(string(raw))

	// 3. Edição: nome do arquivo tem prioridade; senão, cabeçalho/rodapé.
	edicao := edicaoDoNome
	pendente := false

	if edicao == 0 {
		linhas := strings.Split(original, "\n")
		edicaoCab, pend := ExtrairEdicao(linhas)
		edicao = edicaoCab
		pendente = pend
	}

	// 4. Hash SHA-256.
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])

	return &Document{
		Caminho:          caminho,
		DataPublicacao:   FormatarDataISO(data),
		Edicao:           edicao,
		EdicaoPendente:   pendente,
		TextoOriginal:    original,
		TextoNormalizado: normalizado,
		HashArquivo:      hash,
	}, nil
}
