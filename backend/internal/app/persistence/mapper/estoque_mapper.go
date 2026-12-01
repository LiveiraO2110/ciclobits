package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToEstoqueModel(e entity.EstoqueEntity) model.Estoque {
	return model.Estoque{
		ID:                   e.ID,
		MaterialCodigo:       e.Material.Codigo,
		QuantidadeDisponivel: e.QuantidadeDisponivel,
		QuantidadeReservada:  e.QuantidadeReservada,
		EstoqueMinimo:        e.EstoqueMinimo,
		DataAtualizacao:      e.DataAtualizacao,
	}
}

func ToEstoqueEntity(m model.Estoque) entity.EstoqueEntity {
	return entity.EstoqueEntity{
		ID:                   m.ID,
		Material:             materialEntityDaFK(m.MaterialCodigo, m.Material),
		QuantidadeDisponivel: m.QuantidadeDisponivel,
		QuantidadeReservada:  m.QuantidadeReservada,
		EstoqueMinimo:        m.EstoqueMinimo,
		DataAtualizacao:      m.DataAtualizacao,
	}
}

func ToEstoqueDTO(e entity.EstoqueEntity) dto.EstoqueDTO {
	return dto.EstoqueDTO{
		Material:             e.Material.Codigo,
		Descricao:            e.Material.Descricao,
		QuantidadeDisponivel: e.QuantidadeDisponivel,
		QuantidadeReservada:  e.QuantidadeReservada,
		EstoqueMinimo:        e.EstoqueMinimo,
		DataAtualizacao:      formatarData(e.DataAtualizacao),
		SaldoLivre:           arredondar(e.QuantidadeDisponivel - e.QuantidadeReservada),
	}
}
