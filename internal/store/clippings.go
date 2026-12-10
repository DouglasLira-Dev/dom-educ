// Package store — prancheta.
//
// As funções deste arquivo pertencem à Fase 4. Na Fase 1, o arquivo
// existe apenas para reservar o espaço e documentar o contrato.
package store

// TODO(Fase 4): implementar CRUD da prancheta.
//
// Contrato previsto:
//
//	Clipping struct {
//	    ID            int64
//	    DocumentID    int64
//	    AtoID         sql.NullInt64
//	    Texto         string
//	    Edicao        sql.NullInt64
//	    DataPublicacao sql.NullString
//	    TipoOrigem    string // "ato" | "selecao_livre"
//	    Ordem         int
//	    CriadoEm      string
//	}
//
//	AdicionarClipping(c Clipping) (int64, error)
//	RemoverClipping(id int64) error
//	ListarClippings() ([]Clipping, error)
//	FiltrarClippings(termo string) ([]Clipping, error)
//	ReordenarClippings(ids []int64) error
//	LimparClippings() error
//	GetClippingsByIDs(ids []int64) ([]Clipping, error)