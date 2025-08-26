package usecase_hrfin

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"
)

type HrfinUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewHrfinUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) HrfinUsecase {
	return &HrfinUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
