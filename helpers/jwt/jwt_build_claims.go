package helpers

import (
	"ms-bagus-scheduler/helpers"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
)

func BuildJWTClaims(ttl time.Duration, userId string) (claims jwt.MapClaims) {
	encryptedUserId := helpers.Encrypt(userId)
	now := time.Now().UTC()
	claims = make(jwt.MapClaims)
	claims["dat"] = encryptedUserId
	claims["exp"] = now.Add(ttl).Unix()
	claims["iat"] = now.Unix()
	claims["nbf"] = now.Unix()
	return
}
