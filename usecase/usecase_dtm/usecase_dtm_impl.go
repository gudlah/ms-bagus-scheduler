package usecase_dtm

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
)

type DtmUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewDtmUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) DtmUsecase {
	return &DtmUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
