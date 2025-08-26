package delivery_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (delivery *DtmDeliveryImpl) GetDtmGajiSingleDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	var response dto.Res
	var httpCode int

	idParam := ginContext.Param("id")
	idInt, err := strconv.Atoi(idParam)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		httpCode, response = delivery.DtmUsecase.GetDtmGajiSingleUsecase(kosong, idInt)
	}

	ginContext.JSON(httpCode, response)
}
