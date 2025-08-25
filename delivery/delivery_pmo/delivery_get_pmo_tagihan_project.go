package delivery_pmo

import (
	"encoding/json"
	"io"
	"ms-sv-sim/helpers"
	"ms-sv-sim/models/dto"
	"ms-sv-sim/models/entity"

	"github.com/gin-gonic/gin"
)

func (delivery *PmoDeliveryImpl) GetPmoTagihanProjectDelivery(ginContext *gin.Context) {
	kosong := dto.ResPagination{
		Results:   make([]entity.PmoTagihanProject, 0),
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
			httpCode, response = delivery.PmoUsecase.GetPmoTagihanProjectUsecase(kosong, reqStruct)
		}
	}

	ginContext.JSON(httpCode, response)
}
