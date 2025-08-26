package usecase_dashboard

import "ms-bagus-scheduler/models/dto"

type DashboardUsecase interface {
	GetDataDashboardUsecase(kosong interface{}, userId string) (int, dto.Res)
}
