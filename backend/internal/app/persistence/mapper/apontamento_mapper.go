package mapper

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToApontamentoModel(e entity.ApontamentoEntity) model.Apontamento {
	return model.Apontamento{
		ID:                  e.ID,
		OrdemProducaoNumero: e.OrdemProducaoNumero,
		Data:                e.Data,
		QuantidadeProduzida: e.QuantidadeProduzida,
		QuantidadeRefugada:  e.QuantidadeRefugada,
	}
}

func ToApontamentoEntity(m model.Apontamento) entity.ApontamentoEntity {
	return entity.ApontamentoEntity{
		ID:                  m.ID,
		OrdemProducaoNumero: m.OrdemProducaoNumero,
		Data:                m.Data,
		QuantidadeProduzida: m.QuantidadeProduzida,
		QuantidadeRefugada:  m.QuantidadeRefugada,
	}
}
