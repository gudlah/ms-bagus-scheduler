package usecase_jwt

import (
	jwtHelpers "ms-bagus-scheduler/helpers/jwt"
	"ms-bagus-scheduler/models/dto"
	"time"
)

func (usecase *JwtUsecaseImpl) GenerateJwtUsecase(userId string, isRememberMe bool) (res dto.ResDownstreamJwt, err error) {
	totalJam := usecase.ServerConfig.ExpiredHourJwt
	if isRememberMe {
		totalJam *= usecase.ServerConfig.ExpiredDayJwtRememberMe
	}
	expiredTime := time.Duration(totalJam)
	durasi := time.Hour * expiredTime
	token, err := jwtHelpers.CreateTokenJWT(usecase.SecretKey.PrivateKey, durasi, userId)
	if err == nil {
		res = jwtHelpers.BuildOutputJWT(token, userId, durasi)
	}
	return
}
