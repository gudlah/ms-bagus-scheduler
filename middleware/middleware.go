package middleware

import (
	"ms-bagus-scheduler/delivery/delivery_jwt"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"strings"

	"github.com/gin-gonic/gin"
)

func JwtAuth(jwtDelivery delivery_jwt.JwtDelivery) gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)

		var response dto.Res
		var httpCode int
		var err error
		var userId string

		authHeader := ginContext.GetHeader("Authorization")
		if !strings.Contains(authHeader, "Bearer") {
			httpCode, response = helpers.ResInvalidCredential(kosong)
		} else {
			token := strings.Replace(authHeader, "Bearer ", "", -1)
			userId, err = jwtDelivery.ValidateTokenDelivery(token)
			if err != nil {
				httpCode, response = helpers.ResInvalidCredential(kosong)
			} else {
				httpCode, response = helpers.ResSuccess(true, "0000", "Successfully", nil)
			}
		}

		ginContext.Set("userId", userId)
		if httpCode != 200 {
			ginContext.AbortWithStatusJSON(httpCode, response)
		}
	}
}
