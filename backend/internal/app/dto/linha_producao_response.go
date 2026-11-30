package dto

type LinhaProducaoDTO struct {
	Codigo          string `json:"codigo"`
	Nome            string `json:"nome"`
	Responsavel     string `json:"responsavel"`
	CapacidadeUnDia int16  `json:"capacidade_un_dia"`
}

// EtapaLinhaDTO corresponde ao schema EtapaLinha.
type EtapaLinhaDTO struct {
	Sequencia int    `json:"sequencia"`
	Recurso   string `json:"recurso"`
	Descricao string `json:"descricao"`
}

// LinhaDetalheDTO corresponde ao schema LinhaDetalhe.
type LinhaDetalheDTO struct {
	Codigo            string             `json:"codigo"`
	Nome              string             `json:"nome"`
	Responsavel       string             `json:"responsavel"`
	CapacidadeUnDia   int16              `json:"capacidade_un_dia"`
	OrdensAtivas      int                `json:"ordens_ativas"`
	UnidadesRestantes int                `json:"unidades_restantes"`
	CargaDias         int                `json:"carga_dias"`
	Etapas            []EtapaLinhaDTO    `json:"etapas"`
	Ordens            []OrdemProducaoDTO `json:"ordens"`
}
