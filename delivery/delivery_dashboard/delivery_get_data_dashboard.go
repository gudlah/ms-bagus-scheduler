package delivery_dashboard

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	"github.com/gin-gonic/gin"
)

func (delivery *DashboardDeliveryImpl) GetDataDashboardDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)

	var response dto.Res
	var httpCode int

	userId := ginContext.GetString("userId")

	httpCode, response = delivery.DashboardUsecase.GetDataDashboardUsecase(kosong, userId)

	ginContext.JSON(httpCode, response)
}
