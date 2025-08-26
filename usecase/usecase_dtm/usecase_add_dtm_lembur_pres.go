package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmLemburPresUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmLemburPres) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmLemburPres, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmLemburPres{
				Nama:       request.Nama,
				Nip:        request.Nip,
				NoRekening: request.NoRekening,
				Total:      request.Total,
				Bank:       request.Bank,
				Keterangan: request.Keterangan,
				Status:     request.Status,
				TglTrf:     helpers.StringToTime(request.TglTrf),
				Bulan:      helpers.StringToTime(request.Bulan),
				CreatedAt:  sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmLemburPresRepository(dataInsert)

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
