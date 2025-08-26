package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmGajiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmGaji) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmGaji, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmGaji{
				Nama:        request.Nama,
				Nip:         request.Nip,
				KontrakSd:   helpers.StringToTime(request.KontrakSd),
				GajiGross:   request.GajiGross,
				GajiNet:     request.GajiNet,
				Gaji13:      request.Gaji13,
				THR:         request.THR,
				HonorProyek: request.HonorProyek,
				Penjelasan:  request.Penjelasan,
				BPJSTkKryw:  request.BPJSTkKryw,
				BPJSKesKryw: request.BPJSKesKryw,
				PPH21:       request.PPH21,
				LemburDrHr:  request.LemburDrHr,
				Periode:     helpers.StringToTime(request.Periode),
				CreatedAt:   sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmGajiRepository(dataInsert)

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
