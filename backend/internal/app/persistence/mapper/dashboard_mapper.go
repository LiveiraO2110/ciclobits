package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
)

func ToDashboardDTO(d entity.DashboardEntity) dto.DashboardDTO {
	r := dto.DashboardDTO{
		DataReferencia: formatarData(d.DataReferencia),
		Kpis:           dto.KpisDashboardDTO(d.Kpis),
		Alertas:        make([]dto.AlertaDashboardDTO, 0, len(d.Alertas)),
		CargaLinhas:    make([]dto.CargaLinhaDTO, 0, len(d.CargaLinhas)),
	}
	for _, a := range d.Alertas {
		r.Alertas = append(r.Alertas, dto.AlertaDashboardDTO(a))
	}
	for _, l := range d.CargaLinhas {
		r.CargaLinhas = append(r.CargaLinhas, dto.CargaLinhaDTO{
			Linha:           l.Linha.Codigo,
			Nome:            l.Linha.Nome,
			CargaDias:       l.CargaDias,
			OrdensAtivas:    l.OrdensAtivas,
			CapacidadeUnDia: l.Linha.CapacidadeUnDia,
		})
	}
	return r
}
