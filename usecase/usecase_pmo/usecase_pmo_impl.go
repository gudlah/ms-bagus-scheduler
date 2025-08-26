package usecase_pmo

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"
)

type PmoUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewPmoUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) PmoUsecase {
	return &PmoUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
