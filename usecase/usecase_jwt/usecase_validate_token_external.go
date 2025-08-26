package usecase_jwt

import (
	"ms-bagus-scheduler/helpers"
	jwtHelpers "ms-bagus-scheduler/helpers/jwt"
	"ms-bagus-scheduler/models/dto"

	jwt "github.com/dgrijalva/jwt-go"
)

func (usecase *JwtUsecaseImpl) ValidateTokenExternalUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamValidateToken) (httpCode int, res dto.Res) {
	key, err := jwt.ParseRSAPublicKeyFromPEM(usecase.SecretKey.PublicKey)
	if err != nil {
		return helpers.ResGeneralSystemError(kosong)
	} else {
		tok, err := jwtHelpers.ParsingJwt(bodyRequest.Token, key)
		if err != nil {
			return helpers.ResInvalidCredential(kosong)
		} else {
			claims, ok := tok.Claims.(jwt.MapClaims)
			if !ok || !tok.Valid {
				return helpers.ResInvalidCredential(kosong)
			} else {
				datString := helpers.InterfaceToString(claims["dat"])
				userId, err := helpers.Decrypt(string(datString))
				if err != nil {
					return helpers.ResInvalidCredential(kosong)
				} else {
					return helpers.ResSuccess(true, "0000", "Successfully", dto.ResDownstreamValidateToken{UserId: userId})
				}
			}
		}
	}
}
