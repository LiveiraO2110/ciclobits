package dto

type RecursoDTO struct {
	Codigo             string  `json:"codigo"`
	Descricao          string  `json:"descricao"`
	Tipo               string  `json:"tipo"`
	CapacidadeHorasDia float64 `json:"capacidade_horas_dia"`
	Status             string  `json:"status"`
	Linha              *string `json:"linha"`
}
