package usecase_pmo

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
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
