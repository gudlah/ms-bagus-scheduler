package usecase_hrfin

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *HrfinUsecaseImpl) AddHrfinBpjsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinBpjs) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.HrfinBpjs, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.HrfinBpjs{
				Nama:         request.Nama,
				Nip:          request.Nip,
				BpjsTkTotal:  request.BpjsTkTotal,
				BpjsKesTotal: request.BpjsKesTotal,
				Bulan:        helpers.StringToTime(request.Bulan),
				CreatedAt:    sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertHrfinBpjsRepository(dataInsert)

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
