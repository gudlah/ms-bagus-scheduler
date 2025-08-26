package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmMappingUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmMapping) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmMapping, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmMapping{
				Nama:                request.Nama,
				Nip:                 request.Nip,
				Role:                request.Role,
				Tim:                 request.Tim,
				DivisiClient:        request.DivisiClient,
				Bulan:               helpers.StringToTime(request.Bulan),
				NamaSingkatanProyek: request.NamaSingkatanProyek,
				CreatedAt:           sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmMappingRepository(dataInsert)

		if err != nil {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
		}
	} else {
		httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
	}

	return
}
