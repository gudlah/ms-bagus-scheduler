package usecase_dashboard

import (
	"ms-bagus-scheduler/repository/repository_database"
)

type DashboardUsecaseImpl struct {
	DatabaseRepository repository_database.DatabaseRepository
}

func NewDashboardUsecase(databaseRepository repository_database.DatabaseRepository) DashboardUsecase {
	return &DashboardUsecaseImpl{
		DatabaseRepository: databaseRepository,
	}
}
