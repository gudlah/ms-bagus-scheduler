package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmKontrakTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmKontrakTalent) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmKontrakTalent, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmKontrakTalent{
				Nama:         request.Nama,
				Nip:          request.Nip,
				Nik:          request.Nik,
				StatusNikah:  request.StatusNikah,
				NoKontrak:    request.NoKontrak,
				TglStart:     helpers.StringToTime(request.TglStart),
				TglStop:      helpers.StringToTime(request.TglStop),
				JenisKontrak: request.JenisKontrak,
				TglInput:     helpers.StringToTime(request.TglInput),
				CreatedAt:    sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmKontrakTalentRepository(dataInsert)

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
