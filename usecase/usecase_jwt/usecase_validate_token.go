package usecase_jwt

import (
	"fmt"
	"ms-bagus-scheduler/helpers"
	jwtHelpers "ms-bagus-scheduler/helpers/jwt"

	jwt "github.com/dgrijalva/jwt-go"
)

func (usecase *JwtUsecaseImpl) ValidateTokenUsecase(signedToken string) (userId string, err error) {
	key, err := jwt.ParseRSAPublicKeyFromPEM(usecase.SecretKey.PublicKey)
	if err != nil {
		return
	}

	tok, err := jwtHelpers.ParsingJwt(signedToken, key)
	if err != nil {
		return
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok || !tok.Valid {
		err = fmt.Errorf("validate: invalid")
		return
	}

	datString := helpers.InterfaceToString(claims["dat"])
	userId, err = helpers.Decrypt(string(datString))
	if err != nil {
		return
	}

	cekUser, err := usecase.DatabaseRepository.GetUserByUserIdRepository(userId)
	if err == nil {
		userId = cekUser.UserId
	}

	return
}
