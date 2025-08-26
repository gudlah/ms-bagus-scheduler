package delivery_pmo

import (
	"encoding/json"
	"io"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	"github.com/gin-gonic/gin"
)

func (delivery *PmoDeliveryImpl) AddPmoTagihanTalentDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	var response dto.Res
	var httpCode int

	request, err := io.ReadAll(ginContext.Request.Body)
	reqStruct := dto.ReqStructAddPmoTagihanTalent{}
	json.Unmarshal(request, &reqStruct)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		err := delivery.Validate.Struct(reqStruct)
		if err != nil {
			httpCode, response = helpers.ResInvalidValue(kosong)
		} else {
			httpCode, response = delivery.PmoUsecase.AddPmoTagihanTalentUsecase(kosong, reqStruct)
		}
	}

	ginContext.JSON(httpCode, response)
}
