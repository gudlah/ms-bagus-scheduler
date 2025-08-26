package usecase_hrfin

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *HrfinUsecaseImpl) AddHrfinRekeningUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinRekening) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.HrfinRekening, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.HrfinRekening{
				NamaTalent: request.NamaTalent,
				Nip:        request.Nip,
				NoRekening: request.NoRekening,
				Bank:       request.Bank,
				CreatedAt:  sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertHrfinRekeningRepository(dataInsert)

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
