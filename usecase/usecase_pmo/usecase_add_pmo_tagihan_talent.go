package usecase_pmo

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *PmoUsecaseImpl) AddPmoTagihanTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPmoTagihanTalent) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.PmoTagihanTalent, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.PmoTagihanTalent{
				Nama:                    request.Nama,
				Nip:                     request.Nip,
				RoleDiClient:            request.RoleDiClient,
				Role:                    request.Role,
				Tim:                     request.Tim,
				DivisiClient:            request.DivisiClient,
				PicClient:               request.PicClient,
				SingkatanProyek:         request.SingkatanProyek,
				JmlTagihanMandaysPlan:   request.JmlTagihanMandaysPlan,
				JmlTagihanMandaysActual: request.JmlTagihanMandaysActual,
				Termin:                  request.Termin,
				TglStartTermin:          helpers.StringToTime(request.TglStartTermin),
				TglStopTermin:           helpers.StringToTime(request.TglStopTermin),
				BulanTagihan:            helpers.StringToTime(request.BulanTagihan),
				Status1:                 helpers.StringToTime(request.Status1),
				Status2:                 helpers.StringToTime(request.Status2),
				Penjelasan:              request.Penjelasan,
				CreatedAt:               sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertPmoTagihanTalentRepository(dataInsert)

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
