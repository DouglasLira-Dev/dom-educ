package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Document é o resultado do parse de um arquivo .txt do DOM.
type Document struct {
	Caminho          string
	DataPublicacao   string // ISO YYYY-MM-DD
	Edicao           int
	EdicaoPendente   bool
	TextoOriginal    string
	TextoNormalizado string
	HashArquivo      string // SHA-256 hex
}

// ParseDocumento lê o conteúdo bruto de um .txt e devolve o Document
// pronto para indexação, sem tocar em banco e sem segmentar atos.
//
// Fluxo:
//  1. Extrai data (e edição opcional) do nome do arquivo.
//  2. Normaliza o texto (hifenização de PDF + espaços).
//  3. Extrai edição do cabeçalho/rodapé, se o nome não trouxe.
//  4. Calcula SHA-256 do raw.
func ParseDocumento(caminho string, raw []byte) (*Document, error) {
	data, edicaoDoNome, err := ExtrairDataDoNome(caminho)
	if err != nil {
		return nil, fmt.Errorf("ParseDocumento: %w", err)
	}

	if len(raw) == 0 {
		return nil, fmt.Errorf("ParseDocumento: arquivo vazio: %s", caminho)
	}

	original, normalizado := Normalizar(string(raw))

	edicao := edicaoDoNome
	pendente := false

	if edicao == 0 {
		linhas := strings.Split(original, "\n")
		edicaoCab, pend := ExtrairEdicao(linhas)
		edicao = edicaoCab
		pendente = pend
	}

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
