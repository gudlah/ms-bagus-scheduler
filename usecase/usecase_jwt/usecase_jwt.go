package usecase_jwt

import (
	"ms-bagus-scheduler/models/dto"
)

type JwtUsecase interface {
	GenerateJwtUsecase(userId string, isRememberMe bool) (dto.ResDownstreamJwt, error)
	ValidateTokenUsecase(signedToken string) (string, error)
	ValidateTokenExternalUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamValidateToken) (int, dto.Res)
}
