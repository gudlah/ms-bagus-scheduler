package delivery_auth

import (
	"ms-bagus-scheduler/models/dto"

	"github.com/gin-gonic/gin"
)

func (delivery *AuthDeliveryImpl) GetMenusDelivery(ginContext *gin.Context) {
	kosong := make([]dto.ResOutputGetMenuTypes, 0)

	var response dto.Res
	var httpCode int

	userId := ginContext.GetString("userId")

	httpCode, response = delivery.AuthUsecase.GetMenuUsecase(kosong, userId)

	ginContext.JSON(httpCode, response)
}
