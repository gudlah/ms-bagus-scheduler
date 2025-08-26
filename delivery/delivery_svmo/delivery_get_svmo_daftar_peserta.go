package delivery_svmo

import (
	"encoding/json"
	"io"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"

	"github.com/gin-gonic/gin"
)

func (delivery *SvmoDeliveryImpl) GetSvmoDaftarPesertaDelivery(ginContext *gin.Context) {
	kosong := dto.ResPagination{
		Results:   make([]entity.SvmoDaftarPeserta, 0),
		Paginator: dto.Paginator{},
	}

	var response dto.Res
	var httpCode int

	request, err := io.ReadAll(ginContext.Request.Body)
	reqStruct := dto.ReqStructPaginationGeneral{}
	json.Unmarshal(request, &reqStruct)

	if err != nil {
		httpCode, response = helpers.ResInvalidValue(kosong)
	} else {
		err := delivery.Validate.Struct(reqStruct)
		if err != nil {
			httpCode, response = helpers.ResInvalidValue(kosong)
		} else {
			httpCode, response = delivery.SvmoUsecase.GetSvmoDaftarPesertaUsecase(kosong, reqStruct)
		}
	}

	ginContext.JSON(httpCode, response)
}
