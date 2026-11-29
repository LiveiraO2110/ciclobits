package entity

type RecursoEntity struct {
	Codigo             string
	Descricao          string
	Tipo               string
	CapacidadeHorasDia float64
	Status             string
	LinhaProducao      *LinhaProducaoEntity // opcional no contrato
}
