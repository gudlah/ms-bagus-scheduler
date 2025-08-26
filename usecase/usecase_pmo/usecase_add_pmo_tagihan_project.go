package usecase_pmo

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *PmoUsecaseImpl) AddPmoTagihanProjectUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPmoTagihanProject) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.PmoTagihanProject, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.PmoTagihanProject{
				NoSpk:                 request.NoSpk,
				NamaPekerjaan:         request.NamaPekerjaan,
				Singkatan:             request.Singkatan,
				Client:                request.Client,
				TglStart:              helpers.StringToTime(request.TglStart),
				TglStop:               helpers.StringToTime(request.TglStop),
				HargaDgPpn:            request.HargaDgPpn,
				HargaTnpPpn:           request.HargaTnpPpn,
				NoTermin:              request.NoTermin,
				JmlTagihan:            request.JmlTagihan,
				TglTagihan:            helpers.StringToTime(request.TglTagihan),
				TglMasuk:              helpers.StringToTime(request.TglMasuk),
				Status:                request.Status,
				Penjelasan:            request.Penjelasan,
				SisaTerminBlmTertagih: request.SisaTerminBlmTertagih,
				CreatedAt:             sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertPmoTagihanProjectRepository(dataInsert)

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
