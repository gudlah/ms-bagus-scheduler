package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviRiskRegUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviRiskReg) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviRiskReg, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviRiskReg{
				RiskId:            request.RiskId,
				Kategori:          request.Kategori,
				Rangkuman:         request.Rangkuman,
				Lokasi:            request.Lokasi,
				Pemilik:           request.Pemilik,
				KontrolEksisting:  request.KontrolEksisting,
				Likelihood:        request.Likelihood,
				Dampak:            request.Dampak,
				SkorAwal:          request.SkorAwal,
				TingkatAwal:       request.TingkatAwal,
				PilihanPenanganan: request.PilihanPenanganan,
				KontrolDiusulkan:  request.KontrolDiusulkan,
				LikelihoodPasca:   request.LikelihoodPasca,
				DampakPasca:       request.DampakPasca,
				SkorPasca:         request.SkorPasca,
				TingkatPasca:      request.TingkatPasca,
				Keterangan:        request.Keterangan,
				Referensi:         request.Referensi,
				CreatedAt:         sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviRiskRegRepository(dataInsert)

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
