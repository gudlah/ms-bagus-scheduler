package delivery_dtm

import (
	"encoding/json"
	"io"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	"github.com/gin-gonic/gin"
)

func (delivery *DtmDeliveryImpl) AddDtmKontrakTalentDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	var response dto.Res
	var httpCode int

	request, err := io.ReadAll(ginContext.Request.Body)
	reqStruct := dto.ReqStructAddDtmKontrakTalent{}
	json.Unmarshal(request, &reqStruct)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		err := delivery.Validate.Struct(reqStruct)
		if err != nil {
			httpCode, response = helpers.ResInvalidValue(kosong)
		} else {
			httpCode, response = delivery.DtmUsecase.AddDtmKontrakTalentUsecase(kosong, reqStruct)
		}
	}

	ginContext.JSON(httpCode, response)
}
