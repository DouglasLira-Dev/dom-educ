package indexer

import (
	"strings"
	"testing"
)

// Testes baseados em trechos REAIS do DOM do Recife (edição 143, 08/12/2026).
// Os casos cobrem os 4 padrões de hifenização mais comuns:
//   - soft hyphen + newline (U+00AD)
//   - hífen comum + newline + minúscula
//   - acentos depois do hífen
//   - preservação de hífen legítimo (não juntar)

func TestJuntarHifenizacao(t *testing.T) {
	casos := []struct {
		nome     string
		entrada  string
		esperado string
	}{
		{
			nome:     "soft hyphen simples: Gover no",
			entrada:  "Gover\u00AD\nno",
			esperado: "Governo",
		},
		{
			nome:     "soft hyphen com espaço antes do newline",
			entrada:  "Gover\u00AD \nno",
			esperado: "Governo",
		},
		{
			nome:     "hífen comum + newline + minúscula: investi-mentos",
			entrada:  "investi-\nmentos",
			esperado: "investimentos",
		},
		{
			nome:     "hífen comum + espaço + newline: habita- ção",
			entrada:  "habita- \nção",
			esperado: "habitação",
		},
		{
			nome:     "hífen + newline + acento: ges- tão",
			entrada:  "ges-\ntão",
			esperado: "gestão",
		},
		{
			nome:     "hífen + newline + letra acentuada maiúscula NÃO é juntado",
			entrada:  "Brasil-\nDECRETO",
			esperado: "Brasil-\nDECRETO", // regra só junta com minúscula
		},
		{
			nome:     "hífen legítimo no meio da linha é preservado",
			entrada:  "bem-estar social",
			esperado: "bem-estar social",
		},
		{
			nome:     "CRLF é convertido para LF",
			entrada:  "linha1\r\nlinha2\r\nlinha3",
			esperado: "linha1\nlinha2\nlinha3",
		},
		{
			nome:     "CR sozinho (Mac antigo) é convertido para LF",
			entrada:  "linha1\rlinha2",
			esperado: "linha1\nlinha2",
		},
		{
			nome:     "múltiplas hifenizações no mesmo texto",
			entrada:  "Gover\u00AD\nno e investi-\nmentos em habita-\nção",
			esperado: "Governo e investimentos em habitação",
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			obtido := JuntarHifenizacao(c.entrada)
			if obtido != c.esperado {
				t.Errorf("JuntarHifenizacao(%q)\n  obtido:  %q\n  esperado: %q",
					c.entrada, obtido, c.esperado)
			}
		})
	}
}

func TestNormalizar(t *testing.T) {
	casos := []struct {
		nome                string
		entrada             string
		esperadoOriginal    string
		esperadoNormalizado string
	}{
		{
			nome:                "texto vazio",
			entrada:             "",
			esperadoOriginal:    "",
			esperadoNormalizado: "",
		},
		{
			nome:                "só espaços",
			entrada:             "   \n\n  \t  ",
			esperadoOriginal:    "   \n\n  \t  ",
			esperadoNormalizado: "",
		},
		{
			nome:                "hifenização de PDF em uma palavra",
			entrada:             "O Gover\u00AD\nno do Recife decretou.",
			esperadoOriginal:    "O Governo do Recife decretou.",
			esperadoNormalizado: "O Governo do Recife decretou.",
		},
		{
			nome:                "espaços múltiplos colapsados no normalizado",
			entrada:             "Nomear    FULANO     DE TAL.",
			esperadoOriginal:    "Nomear    FULANO     DE TAL.",
			esperadoNormalizado: "Nomear FULANO DE TAL.",
		},
		{
			nome:                "tabs colapsados no normalizado",
			entrada:             "Art.\t1º\tNomear.",
			esperadoOriginal:    "Art.\t1º\tNomear.",
			esperadoNormalizado: "Art. 1º Nomear.",
		},
		{
			nome:                "quebras triplas reduzidas a duplas no normalizado",
			entrada:             "Ato 1\n\n\n\nAto 2",
			esperadoOriginal:    "Ato 1\n\n\n\nAto 2",
			esperadoNormalizado: "Ato 1\n\nAto 2",
		},
		{
			nome:                "quebra dupla preservada (separador de ato)",
			entrada:             "Ato 1\n\nAto 2",
			esperadoOriginal:    "Ato 1\n\nAto 2",
			esperadoNormalizado: "Ato 1\n\nAto 2",
		},
		{
			nome:                "trim de espaços nas bordas do normalizado",
			entrada:             "\n\n  Ato 1  \n\n",
			esperadoOriginal:    "\n\n  Ato 1  \n\n",
			esperadoNormalizado: "Ato 1",
		},
		{
			nome:                "acentos preservados (FTS5 cuida da busca)",
			entrada:             "habitação, gestão, investimentos",
			esperadoOriginal:    "habitação, gestão, investimentos",
			esperadoNormalizado: "habitação, gestão, investimentos",
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			original, normalizado := Normalizar(c.entrada)

			if original != c.esperadoOriginal {
				t.Errorf("Normalizar(%q).original\n  obtido:  %q\n  esperado: %q",
					c.entrada, original, c.esperadoOriginal)
			}
			if normalizado != c.esperadoNormalizado {
				t.Errorf("Normalizar(%q).normalizado\n  obtido:  %q\n  esperado: %q",
					c.entrada, normalizado, c.esperadoNormalizado)
			}
		})
	}
}

// TestNormalizar_Idempotencia garante que rodar Normalizar duas vezes
// produz o mesmo resultado. Importante porque a reindexação pode passar
// o texto normalizado de novo pelo pipeline.
func TestNormalizar_Idempotencia(t *testing.T) {
	entrada := "O Gover\u00AD\nno   do   Recife\n\n\n\ninvesti-\nmentos em habita- \nção."

	original1, normalizado1 := Normalizar(entrada)
	original2, normalizado2 := Normalizar(original1)

	if original1 != original2 {
		t.Errorf("original não é idempotente:\n  1ª: %q\n  2ª: %q", original1, original2)
	}
	if normalizado1 != normalizado2 {
		t.Errorf("normalizado não é idempotente:\n  1ª: %q\n  2ª: %q", normalizado1, normalizado2)
	}
}

// TestJuntarHifenizacao_AmostraReal valida com um trecho real do DOM 143
// que mistura vários padrões. Serve como regressão: se alguém mexer nos
// regex no futuro, este teste avisa se o comportamento real mudou.
func TestJuntarHifenizacao_AmostraReal(t *testing.T) {
	// Trecho típico de um decreto do DOM, com hifenização de PDF.
	entrada := "O PREFEITO DO RECIFE, no uso de suas atribuições legais,\n" +
		"considerando a necessidade de Gover\u00AD\nno digital e a\n" +
		"modernização da ges-\ntão pública municipal, com investi-\n" +
		"mentos em habita-\nção popular,\n" +
		"\n" +
		"DECRETA:"

	esperado := "O PREFEITO DO RECIFE, no uso de suas atribuições legais,\n" +
		"considerando a necessidade de Governo digital e a\n" +
		"modernização da gestão pública municipal, com investimentos em habitação popular,\n" +
		"\n" +
		"DECRETA:"

	obtido := JuntarHifenizacao(entrada)
	if obtido != esperado {
		t.Errorf("amostra real divergiu:\n--- obtido ---\n%s\n--- esperado ---\n%s",
			obtido, esperado)
	}

	// Sanidade extra: nenhuma palavra-chave deve conter soft hyphen
	// ou hífen seguido de quebra de linha depois da normalização.
	for _, proibido := range []string{"\u00AD", "Gover\n", "investi-", "habita-", "ges-"} {
		if strings.Contains(obtido, proibido) {
			t.Errorf("texto normalizado ainda contém %q", proibido)
		}
	}
}
