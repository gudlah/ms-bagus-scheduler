package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviSalesUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviSales) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviSales, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviSales{
				NamaProyek:             request.NamaProyek,
				JenisProyek:            request.JenisProyek,
				DivClient:              request.DivClient,
				DivisiSales:            request.DivisiSales,
				HasilFeasibilityProyek: request.HasilFeasibilityProyek,
				LinkProTekNDokNonTek:   request.LinkProTekNDokNonTek,
				PicAwalSales:           request.PicAwalSales,
				PemetaanTim:            request.PemetaanTim,
				TglSubmitProposal:      helpers.StringToTime(request.TglSubmitProposal),
				Status:                 request.Status,
				CreatedAt:              sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviSalesRepository(dataInsert)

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
