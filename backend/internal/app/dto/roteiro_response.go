package dto

type RoteiroDTO struct {
	Sequencia        int16   `json:"sequencia"`
	Recurso          string  `json:"recurso"`
	TempoUnitarioMin float64 `json:"tempo_unitario_min"`
}
