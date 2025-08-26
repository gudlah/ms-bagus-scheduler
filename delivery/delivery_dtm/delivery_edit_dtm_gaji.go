package delivery_dtm

import (
	"encoding/json"
	"io"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (delivery *DtmDeliveryImpl) EditDtmGajiDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	var response dto.Res
	var httpCode int

	idParam := ginContext.Param("id")
	idInt, err := strconv.Atoi(idParam)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		request, err := io.ReadAll(ginContext.Request.Body)
		reqStruct := dto.ReqStructEditDtmGaji{}
		json.Unmarshal(request, &reqStruct)

		if err != nil {
			httpCode, response = helpers.ResInvalidValue(kosong)
		} else {
			err := delivery.Validate.Struct(reqStruct)
			if err != nil {
				httpCode, response = helpers.ResInvalidValue(kosong)
			} else {
				httpCode, response = delivery.DtmUsecase.EditDtmGajiUsecase(kosong, idInt, reqStruct)
			}
		}
	}

	ginContext.JSON(httpCode, response)
}
