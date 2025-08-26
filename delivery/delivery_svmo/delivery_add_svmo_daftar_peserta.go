package delivery_svmo

import (
	"encoding/json"
	"io"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	"github.com/gin-gonic/gin"
)

func (delivery *SvmoDeliveryImpl) AddSvmoDaftarPesertaDelivery(ginContext *gin.Context) {
	_, _, _, _, _, kosong := helpers.ConfigInit(ginContext)
	var response dto.Res
	var httpCode int

	request, err := io.ReadAll(ginContext.Request.Body)
	reqStruct := dto.ReqStructAddSvmoDaftarPeserta{}
	json.Unmarshal(request, &reqStruct)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		err := delivery.Validate.Struct(reqStruct)
		if err != nil {
			httpCode, response = helpers.ResInvalidValue(kosong)
		} else {
			httpCode, response = delivery.SvmoUsecase.AddSvmoDaftarPesertaUsecase(kosong, reqStruct)
		}
	}

	ginContext.JSON(httpCode, response)
}
