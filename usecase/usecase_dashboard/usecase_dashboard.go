package usecase_dashboard

import "ms-sv-sim/models/dto"

type DashboardUsecase interface {
	GetDataDashboardUsecase(kosong interface{}, userId string) (int, dto.Res)
}
