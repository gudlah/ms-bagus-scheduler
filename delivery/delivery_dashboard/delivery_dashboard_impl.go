package delivery_dashboard

import (
	"ms-sv-sim/usecase/usecase_dashboard"
)

type DashboardDeliveryImpl struct {
	DashboardUsecase usecase_dashboard.DashboardUsecase
}

func NewDashboardDelivery(dashboardUsecase usecase_dashboard.DashboardUsecase) DashboardDelivery {
	return &DashboardDeliveryImpl{
		DashboardUsecase: dashboardUsecase,
	}
}
