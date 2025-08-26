package delivery_auth

import (
	"ms-bagus-scheduler/helpers"

	"github.com/gin-gonic/gin"
)

func (delivery *AuthDeliveryImpl) PageNotFoundDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	httpCode, res := helpers.ResPageNotFound(kosong)
	ginContext.JSON(httpCode, res)
}
