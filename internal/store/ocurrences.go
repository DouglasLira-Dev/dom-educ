// Package store — ocorrências.
//
// As funções deste arquivo pertencem à Fase 3 (leitor). Na Fase 1, o
// arquivo existe apenas para reservar o espaço e documentar o contrato,
// evitando que o pacote fique com "buracos" de responsabilidade.
package store

// TODO(Fase 3): implementar cache de posições de ocorrência.
//
// Contrato previsto:
//
//	InsertOcorrencias(docID int64, termo string, posicoes []int64) error
//	    Persiste as posições de um termo em um documento.
//	    Chamado pelo leitor quando o usuário abre um documento.
//
//	ListOcorrencias(docID int64, termo string) ([]int64, error)
//	    Retorna as posições de um termo. Usado pela caixa "1 de N".
//
//	ClearOcorrencias(docID int64) error
//	    Remove as ocorrências cacheadas de um documento (reindexação).
//
// Enquanto a Fase 3 não chega, essas funções não existem — quem tentar
// chamar terá erro de compilação, o que é intencional (evita uso prematuro).