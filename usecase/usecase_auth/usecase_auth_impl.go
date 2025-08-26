package usecase_auth

import (
	"ms-bagus-scheduler/repository/repository_database"
	"ms-bagus-scheduler/usecase/usecase_jwt"
)

type AuthUsecaseImpl struct {
	DatabaseRepository repository_database.DatabaseRepository
	JwtUsecase         usecase_jwt.JwtUsecase
}

func NewAuthUsecase(databaseRepository repository_database.DatabaseRepository, jwtUsecase usecase_jwt.JwtUsecase) AuthUsecase {
	return &AuthUsecaseImpl{
		DatabaseRepository: databaseRepository,
		JwtUsecase:         jwtUsecase,
	}
}
