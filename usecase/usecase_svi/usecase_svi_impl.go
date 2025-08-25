package usecase_svi

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
)

type SviUsecaseImpl struct {
	AuthConfig         dto.AuthConfig
	DatabaseRepository repository_database.DatabaseRepository
}

func NewSviUsecase(authConfig dto.AuthConfig, databaseRepository repository_database.DatabaseRepository) SviUsecase {
	return &SviUsecaseImpl{
		AuthConfig:         authConfig,
		DatabaseRepository: databaseRepository,
	}
}
