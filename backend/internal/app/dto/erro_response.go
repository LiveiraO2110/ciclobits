package dto

type ErroDetalheDTO struct {
	Campo    string `json:"campo"`
	Mensagem string `json:"mensagem"`
}

// ErroDTO corresponde ao schema Erro.
type ErroDTO struct {
	Codigo   string           `json:"codigo"`
	Mensagem string           `json:"mensagem"`
	Detalhes []ErroDetalheDTO `json:"detalhes,omitempty"`
}
