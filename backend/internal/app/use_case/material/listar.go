package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
)

// ListarMateriais lista os materiais (GET /materiais?tipo=).
type ListarMateriais struct {
	repo materialRepositorio
}

func NewListarMateriais(
	repo materialRepositorio,
) *ListarMateriais {
	return &ListarMateriais{repo: repo}
}

func (l *ListarMateriais) Listar(filtro repository.FiltroMateriais) (
	[]entity.MaterialEntity,
	error,
) {
	if filtro.Tipo != "" && !tipoMaterialValido(filtro.Tipo) {
		return nil, erro.RequisicaoInvalida("TIPO_INVALIDO", "Tipo de material inválido: "+filtro.Tipo+".",
			erro.Detalhe{Campo: "tipo", Mensagem: "use materia_prima, componente ou embalagem"})
	}

	materiaisModel, err := l.repo.Listar(filtro)
	if err != nil {
		return nil, err
	}

	materiais := make([]entity.MaterialEntity, 0, len(materiaisModel))
	for _, model := range materiaisModel {
		materiais = append(materiais, mapper.ToMaterialEntity(model))
	}
	return materiais, nil
}

func tipoMaterialValido(tipo string) bool {
	switch tipo {
	case model.TipoMateriaPrima, model.TipoComponente, model.TipoEmbalagem:
		return true
	}
	return false
}
