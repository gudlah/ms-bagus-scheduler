package usecase_dtm

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"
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
