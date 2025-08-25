package usecase_prcm

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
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
