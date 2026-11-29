package controller

import usecase "ciclobits/internal/app/use_case/dashboard"

type DashboardController struct {
	obter *usecase.ObterDashboard
}

func NewDashboardController(
	obter *usecase.ObterDashboard,
) *DashboardController {
	return &DashboardController{obter: obter}
}
