package usecase_prcm

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"
)

type PrcmUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewPrcmUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) PrcmUsecase {
	return &PrcmUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
