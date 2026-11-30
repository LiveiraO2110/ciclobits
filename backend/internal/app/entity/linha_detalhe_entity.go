package entity

// LinhaDetalheEntity é a linha de produção com a carga calculada, as etapas e as ordens.
type LinhaDetalheEntity struct {
	Linha             LinhaProducaoEntity
	OrdensAtivas      int
	UnidadesRestantes int
	CargaDias         int
	Etapas            []EtapaLinhaEntity
	Ordens            []OrdemProducaoEntity
}

type EtapaLinhaEntity struct {
	Sequencia int
	Recurso   RecursoEntity
}
