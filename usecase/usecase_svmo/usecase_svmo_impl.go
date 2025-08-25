package usecase_svmo

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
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
