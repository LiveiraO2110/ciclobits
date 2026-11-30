package regras

import "ciclobits/internal/app/entity"

// MontarLinhaDetalhe calcula a carga da linha a partir das ordens do cenário.
// Etapas = recursos da linha, na ordem recebida (por código).
func MontarLinhaDetalhe(
	linha entity.LinhaProducaoEntity,
	recursos []entity.RecursoEntity,
	cen *Cenario,
) entity.LinhaDetalheEntity {
	d := entity.LinhaDetalheEntity{
		Linha:  linha,
		Etapas: make([]entity.EtapaLinhaEntity, 0, len(recursos)),
		Ordens: make([]entity.OrdemProducaoEntity, 0),
	}
	for i, r := range recursos {
		d.Etapas = append(d.Etapas, entity.EtapaLinhaEntity{Sequencia: i + 1, Recurso: r})
	}
	for _, o := range cen.Ordens {
		if o.LinhaProducao.Codigo != linha.Codigo {
			continue
		}
		d.Ordens = append(d.Ordens, o)
		if OrdemAberta(o.Status) {
			d.OrdensAtivas++
			d.UnidadesRestantes += QuantidadeRestante(o)
		}
	}
	d.CargaDias = CargaDias(d.UnidadesRestantes, linha.CapacidadeUnDia)
	return d
}
