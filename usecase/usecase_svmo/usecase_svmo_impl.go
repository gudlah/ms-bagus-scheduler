package usecase_svmo

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"
)

type SvmoUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewSvmoUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) SvmoUsecase {
	return &SvmoUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
