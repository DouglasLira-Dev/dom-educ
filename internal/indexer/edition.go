package indexer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Regex para extrair edição e data dos .txt do DOM.
// Compiladas uma vez por processo.
var (
	// Cabeçalho, segunda linha: "ANO LV - Nº 143"
	// O "º" é o ordinal masculino (U+00BA), mas aceitamos "°" (U+00B0)
	// e "o" também, porque PDFs variam.
	reEdicaoCabecalho = regexp.MustCompile(`(?i)\bN[º°o]\s*(\d+)\b`)

	// Rodapé: "Edição nº 143 - 08.12.2026"
	reEdicaoRodape = regexp.MustCompile(`(?i)Edi[çc][ãa]o\s*n[º°o]\s*(\d+)`)

	// Aceita "DOM_YYYY-MM-DD.txt" e "YYYY-MM-DD.txt", com edNNN opcional.
	// O (?:DOM_)? é grupo não-capturante — não interfere nos índices m[1..4].
	reNomeArquivo = regexp.MustCompile(`^(?:DOM_)?(\d{4})-(\d{2})-(\d{2})(?:_ed(\d+))?\.txt$`)
)

// ExtrairEdicao procura o número da edição nas primeiras linhas do
// cabeçalho e, se não achar, no rodapé do documento.
//
// Retorna:
//   - edicao   — número da edição, ou 0 se não encontrada
//   - pendente — true se nem cabeçalho nem rodapé casaram (o card da
//     Fase 2 mostra ✏️ para o usuário corrigir manualmente)
//
// Se cabeçalho e rodapé casarem com valores diferentes, o cabeçalho
// tem prioridade (é a fonte primária do DOM) e o conflito é logado
// via fmt (chamador decide o que fazer — não usamos log aqui porque
// este pacote é testável e não deve ter efeitos colaterais).
func ExtrairEdicao(linhas []string) (edicao int, pendente bool) {
	// 1. Cabeçalho: olha só as primeiras 5 linhas (a segunda linha real
	//    do DOM tem "ANO LV - Nº 143"; 5 dá margem para variações de PDF).
	limite := 5
	if len(linhas) < limite {
		limite = len(linhas)
	}

	cabecalhoEdicao := 0
	for i := 0; i < limite; i++ {
		if m := reEdicaoCabecalho.FindStringSubmatch(linhas[i]); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				cabecalhoEdicao = n
				break
			}
		}
	}

	// 2. Rodapé: procura no texto inteiro. Na prática, o rodapé aparece
	//    na página 3 em diante; varrer tudo é o caminho mais simples e
	//    barato (dezenas de KB por arquivo).
	rodapeEdicao := 0
	for _, linha := range linhas {
		if m := reEdicaoRodape.FindStringSubmatch(linha); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				rodapeEdicao = n
				break
			}
		}
	}

	// 3. Decide.
	switch {
	case cabecalhoEdicao > 0 && rodapeEdicao > 0 && cabecalhoEdicao != rodapeEdicao:
		// Conflito: prioriza o cabeçalho. O chamador pode logar.
		return cabecalhoEdicao, false
	case cabecalhoEdicao > 0:
		return cabecalhoEdicao, false
	case rodapeEdicao > 0:
		return rodapeEdicao, false
	default:
		return 0, true
	}
}

// ExtrairDataDoNome interpreta o nome do arquivo e devolve a data de
// publicação e, quando o nome contém "_edNNN", também o número da edição
// (que tem prioridade sobre o cabeçalho no parser).
//
// Formatos aceitos:
//
//	YYYY-MM-DD.txt          → data, edicao=0
//	YYYY-MM-DD_edNNN.txt    → data, edicao=NNN
//
// Retorna erro se o nome não casar com nenhum dos padrões. O erro inclui
// o caminho para facilitar diagnóstico.
func ExtrairDataDoNome(caminho string) (data time.Time, edicao int, err error) {
	// Isola o nome do arquivo (descarta diretórios).
	base := caminho
	if i := strings.LastIndexAny(caminho, `/\`); i >= 0 {
		base = caminho[i+1:]
	}

	m := reNomeArquivo.FindStringSubmatch(base)
	if m == nil {
		return time.Time{}, 0, fmt.Errorf(
			"nome de arquivo fora do padrão YYYY-MM-DD[_edNNN].txt: %q", base)
	}

	ano, _ := strconv.Atoi(m[1])
	mes, _ := strconv.Atoi(m[2])
	dia, _ := strconv.Atoi(m[3])

	// time.Date valida (mes 13 → normaliza para janeiro do ano seguinte);
	// então checamos explicitamente os componentes depois.
	data = time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
	if data.Year() != ano || int(data.Month()) != mes || data.Day() != dia {
		return time.Time{}, 0, fmt.Errorf(
			"data inválida no nome do arquivo %q (dia=%d, mês=%d, ano=%d)",
			base, dia, mes, ano)
	}

	// Edição opcional vinda do nome (formato YYYY-MM-DD_edNNN.txt).
	if m[4] != "" {
		if n, err := strconv.Atoi(m[4]); err == nil {
			edicao = n
		}
	}

	return data, edicao, nil
}

// FormatarDataISO devolve a data no formato YYYY-MM-DD (para gravar no banco).
// Centralizado aqui para garantir consistência com o que ExtrairDataDoNome
// produz.
func FormatarDataISO(t time.Time) string {
	return t.Format("2006-01-02")
}
