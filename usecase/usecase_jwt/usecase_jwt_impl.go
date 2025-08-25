package usecase_jwt

import (
	"ms-sv-sim/models/dto"
	"ms-sv-sim/repository/repository_database"
)

type JwtUsecaseImpl struct {
	ServerConfig       dto.ServerConfig
	SecretKey          dto.SecretKey
	DatabaseRepository repository_database.DatabaseRepository
}

func NewJwtUsecase(serverConfig dto.ServerConfig, secretKey dto.SecretKey, databaseRepository repository_database.DatabaseRepository) JwtUsecase {
	return &JwtUsecaseImpl{
		ServerConfig:       serverConfig,
		SecretKey:          secretKey,
		DatabaseRepository: databaseRepository,
	}
}
