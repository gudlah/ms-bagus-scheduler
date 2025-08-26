package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
)

func (usecase *SviUsecaseImpl) GetSviProjectMonitoringUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (httpCode int, res dto.Res) {
	offset := helpers.SetOffsetPagination(bodyRequest.Page, bodyRequest.Limit)

	datas, err := usecase.DatabaseRepository.GetSviProjectMonitoringRepository(bodyRequest.Limit, offset)

	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else if len(datas) < 1 {
		httpCode, res = helpers.ResSuccess(false, "1003", "Data not found", kosong)
	} else {
		totalData, err := usecase.DatabaseRepository.GetSviProjectMonitoringPaginationRepository()
		if err != nil {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			paramRequirementPagination := dto.ParamPaginationRequirement{
				Kosong:           kosong,
				Data:             datas,
				JumlahDataTampil: len(datas),
				Page:             bodyRequest.Page,
				Limit:            bodyRequest.Limit,
				TotalData:        totalData,
			}
			dataOutput, httpCodePagination, resPagination := helpers.BuildOutputPagination(paramRequirementPagination)
			if resPagination.ResponseCode == "1002" {
				httpCode, res = httpCodePagination, resPagination
			} else {
				httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", dataOutput)
			}
		}
	}

	return
}
