package indexer

import (
	"regexp"
	"strings"
)

// Ato representa um bloco segmentado de um documento.
type Ato struct {
	Tipo         string // decreto, portaria, extrato, despacho, notificacao, retificacao, pauta, edital, aviso, resolucao, termo, errata, comunicado, noticia, documento
	Numero       string // "40.225", "0206", "" se não aplicável
	DataAto      string // ISO YYYY-MM-DD (extraída do cabeçalho do ato, se possível)
	OffsetInicio int64  // byte offset no TextoOriginal
	OffsetFim    int64  // byte offset no TextoOriginal
	Texto        string // texto do ato (recortado)
}

// Regex de início de ato. Calibrados para 2002 e 2026.
var (
	// DECRETO Nº 40.212 DE 02 DE DEZEMBRO DE 2026
	// DECRETO NO 19.165 DE 30 DE JANEIRO DE 2002
	// DECRETO Nº 19.166/2002
	reDecreto = regexp.MustCompile(`(?m)^DECRETO\s+N[º°Oo]?\.?\s*([\d\.]+)(?:/\d{4})?\s+(?:DE\s+)?(\d{1,2})\s+DE\s+(\w+)\s+DE\s+(\d{4})`)

	// PORTARIA Nº 2593, DE 02 DE DEZEMBRO DE 2026
	// PORTARIA Nº 0206 DE 30 DE JANEIRO DE 2002
	// PORTARIA N.º 0260 DE 01 DE FEVEREIRO DE 2002
	rePortaria = regexp.MustCompile(`(?m)^PORTARIA\s+N[\.º°Oo]?\s*([\d\.]+),?\s+DE\s+(\d{1,2})\s+DE\s+(\w+)\s+DE\s+(\d{4})`)

	reExtrato     = regexp.MustCompile(`(?m)^EXTRATO\s+`)
	reDespacho    = regexp.MustCompile(`(?m)^DESPACHO\s+FINAL`)
	reNotificacao = regexp.MustCompile(`(?m)^N\s*O\s*T\s*I\s*F\s*I\s*C\s*A\s*Ç\s*Ã\s*O`)
	reRetificacao = regexp.MustCompile(`(?m)^R\s*E\s*T\s*I\s*F\s*I\s*C\s*A\s*Ç\s*Ã\s*O`)
	rePauta       = regexp.MustCompile(`(?m)^PAUTA\s+DE\s+JULGAMENTO`)
	reEdital      = regexp.MustCompile(`(?m)^EDITAL\s+N[º°Oo]?\.?\s*[\d\.]+`)
	reAviso       = regexp.MustCompile(`(?m)^AVISO\s+N[º°Oo]?\.?\s*[\d\.]+`)
	reResolucao   = regexp.MustCompile(`(?m)^RESOLU[ÇC][ÃA]O\s+N[º°Oo]?\.?\s*[\d\.]+`)
	reTermo       = regexp.MustCompile(`(?m)^TERMO\s+DE\s+\w+`)
	reErrata      = regexp.MustCompile(`(?m)^ERRATA\b`)
	reComunicado  = regexp.MustCompile(`(?m)^COMUNICADO\b`)
)

// Blacklist: linhas que NÃO são início de ato.
var (
	reSecaoSecretaria = regexp.MustCompile(`(?m)^Secretaria\s+`)
	reSecaoFundacao   = regexp.MustCompile(`(?m)^Funda[çc][ãa]o\s+`)
	reSecaoEmpresa    = regexp.MustCompile(`(?m)^Empresa\s+`)
	reSecaoPoder      = regexp.MustCompile(`(?m)^Poder\s+Executivo`)
	reSeparador       = regexp.MustCompile(`(?m)^_+$`)
	reEditoria        = regexp.MustCompile(`(?m)^Editoria\s+do\s+Di[áa]rio`)
)

// inicioDeAto é o resultado da detecção de um ato em uma posição.
type inicioDeAto struct {
	tipo     string
	numero   string
	dataAto  string
	inicio   int64 // offset do começo da linha que casa
	fimLinha int64 // offset do fim da linha (após o \n)
}

// Segmentar divide o TextoOriginal de um documento em atos.
//
// Regras:
//   - Notícia (página 1, antes do primeiro ato oficial): Tipo="noticia"
//   - Atos oficiais: Tipo = tipo do regex que casou
//   - Anexos, assinaturas, seções: fazem parte do ato anterior
//   - Fallback: se nenhum ato for detectado, cria Tipo="documento"
func Segmentar(doc *Document) ([]Ato, error) {
	texto := doc.TextoOriginal
	if texto == "" {
		return nil, nil
	}

	inicios := detectarInicios(texto)

	// Se não há nenhum ato oficial, o documento inteiro é "noticia" se tiver
	// cara de notícia (tem Poder Executivo em algum lugar, ou tem mais de
	// 5KB antes do primeiro marcador), senão "documento".
	if len(inicios) == 0 {
		tipo := "documento"
		if pareceNoticia(texto) {
			tipo = "noticia"
		}
		return []Ato{{
			Tipo:         tipo,
			OffsetInicio: 0,
			OffsetFim:    int64(len(texto)),
			Texto:        texto,
		}}, nil
	}

	var atos []Ato

	// Se o primeiro ato não começa no byte 0, o trecho anterior é "noticia".
	primeiroInicio := inicios[0].inicio
	if primeiroInicio > 0 {
		prefixo := texto[:primeiroInicio]
		if strings.TrimSpace(prefixo) != "" {
			atos = append(atos, Ato{
				Tipo:         "noticia",
				OffsetInicio: 0,
				OffsetFim:    primeiroInicio,
				Texto:        prefixo,
			})
		}
	}

	// Para cada início, o fim é o próximo início (ou EOF).
	for i, ini := range inicios {
		fim := int64(len(texto))
		if i+1 < len(inicios) {
			fim = inicios[i+1].inicio
		}

		atos = append(atos, Ato{
			Tipo:         ini.tipo,
			Numero:       ini.numero,
			DataAto:      ini.dataAto,
			OffsetInicio: ini.inicio,
			OffsetFim:    fim,
			Texto:        texto[ini.inicio:fim],
		})
	}

	return atos, nil
}

// detectarInicios varre o texto linha a linha procurando inícios de ato.
// Ignora linhas que estão na blacklist (seções, separadores).
func detectarInicios(texto string) []inicioDeAto {
	var inicios []inicioDeAto

	offset := int64(0)
	for _, linha := range strings.Split(texto, "\n") {
		fimLinha := offset + int64(len(linha)) + 1 // +1 pelo \n

		if ini, ok := casarInicio(linha, offset, fimLinha); ok {
			inicios = append(inicios, ini)
		}

		offset = fimLinha
	}

	return inicios
}

// casarInicio testa uma linha contra todos os regex de início de ato.
// Retorna (inicioDeAto, true) se casar, senão (zero, false).
func casarInicio(linha string, offset, fimLinha int64) (inicioDeAto, bool) {
	// Blacklist primeiro.
	if reSecaoSecretaria.MatchString(linha) ||
		reSecaoFundacao.MatchString(linha) ||
		reSecaoEmpresa.MatchString(linha) ||
		reSecaoPoder.MatchString(linha) ||
		reSeparador.MatchString(linha) ||
		reEditoria.MatchString(linha) {
		return inicioDeAto{}, false
	}

	// Ordem importa: tipos mais específicos primeiro.
	if m := reDecreto.FindStringSubmatch(linha); m != nil {
		dataAto := ""
		if len(m) >= 5 {
			dataAto = formatarDataAto(m[2], m[3], m[4])
		}
		return inicioDeAto{
			tipo: "decreto", numero: m[1], dataAto: dataAto,
			inicio: offset, fimLinha: fimLinha,
		}, true
	}

	if m := rePortaria.FindStringSubmatch(linha); m != nil {
		dataAto := ""
		if len(m) >= 5 {
			dataAto = formatarDataAto(m[2], m[3], m[4])
		}
		return inicioDeAto{
			tipo: "portaria", numero: m[1], dataAto: dataAto,
			inicio: offset, fimLinha: fimLinha,
		}, true
	}

	if reExtrato.MatchString(linha) {
		return inicioDeAto{tipo: "extrato", inicio: offset, fimLinha: fimLinha}, true
	}
	if reDespacho.MatchString(linha) {
		return inicioDeAto{tipo: "despacho", inicio: offset, fimLinha: fimLinha}, true
	}
	if reNotificacao.MatchString(linha) {
		return inicioDeAto{tipo: "notificacao", inicio: offset, fimLinha: fimLinha}, true
	}
	if reRetificacao.MatchString(linha) {
		return inicioDeAto{tipo: "retificacao", inicio: offset, fimLinha: fimLinha}, true
	}
	if rePauta.MatchString(linha) {
		return inicioDeAto{tipo: "pauta", inicio: offset, fimLinha: fimLinha}, true
	}
	if reEdital.MatchString(linha) {
		return inicioDeAto{tipo: "edital", inicio: offset, fimLinha: fimLinha}, true
	}
	if reAviso.MatchString(linha) {
		return inicioDeAto{tipo: "aviso", inicio: offset, fimLinha: fimLinha}, true
	}
	if reResolucao.MatchString(linha) {
		return inicioDeAto{tipo: "resolucao", inicio: offset, fimLinha: fimLinha}, true
	}
	if reTermo.MatchString(linha) {
		return inicioDeAto{tipo: "termo", inicio: offset, fimLinha: fimLinha}, true
	}
	if reErrata.MatchString(linha) {
		return inicioDeAto{tipo: "errata", inicio: offset, fimLinha: fimLinha}, true
	}
	if reComunicado.MatchString(linha) {
		return inicioDeAto{tipo: "comunicado", inicio: offset, fimLinha: fimLinha}, true
	}

	return inicioDeAto{}, false
}

// formatarDataAto converte (dia, mês, ano) em ISO YYYY-MM-DD.
// Mês em português ou inglês. Retorna "" se não conseguir parsear.
func formatarDataAto(dia, mes, ano string) string {
	meses := map[string]string{
		"janeiro": "01", "fevereiro": "02", "março": "03", "marco": "03",
		"abril": "04", "maio": "05", "junho": "06",
		"julho": "07", "agosto": "08", "setembro": "09",
		"outubro": "10", "novembro": "11", "dezembro": "12",
	}
	m, ok := meses[strings.ToLower(mes)]
	if !ok {
		return ""
	}
	if len(dia) == 1 {
		dia = "0" + dia
	}
	return ano + "-" + m + "-" + dia
}

// pareceNoticia retorna true se o texto tem cara de notícia (matéria
// jornalística) em vez de ato oficial.
//
// Regras:
//  1. Se contém "Poder Executivo", é página com atos → notícia (a parte
//     antes dos atos é notícia).
//  2. Se tem DECRETO/PORTARIA, tem ato oficial → não é notícia pura.
//  3. Se não tem nenhum dos dois e é curto, é provavelmente notícia.
func pareceNoticia(texto string) bool {
	if strings.Contains(texto, "Poder Executivo") {
		return true
	}
	temAtoOficial := strings.Contains(texto, "DECRETO N") ||
		strings.Contains(texto, "PORTARIA N") ||
		strings.Contains(texto, "EXTRATO ") ||
		strings.Contains(texto, "DESPACHO FINAL")
	if temAtoOficial {
		return false
	}
	// Sem ato oficial: se for curto, é notícia.
	if len(texto) < 5000 {
		return true
	}
	return true
}
