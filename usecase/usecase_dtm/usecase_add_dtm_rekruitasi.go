package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmRekruitasiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmRekruitasi) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmRekruitasi, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmRekruitasi{
				Nama:                request.Nama,
				Nip:                 request.Nip,
				Nik:                 request.Nik,
				Role:                request.Role,
				PlatformRekrutasi:   request.PlatformRekrutasi,
				NilaiTpa:            request.NilaiTpa,
				NilaiTestKompetensi: request.NilaiTestKompetensi,
				NilaiLiveCoding:     request.NilaiLiveCoding,
				NilaiWawancara:      request.NilaiWawancara,
				KetikCepat:          request.KetikCepat,
				SKCK:                request.SKCK,
				CekSosmed:           request.CekSosmed,
				NilaiDU:             request.NilaiDU,
				StatusLulus:         request.StatusLulus,
				LinkCV:              request.LinkCV,
				Catatan:             request.Catatan,
				CreatedAt:           sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmRekruitasiRepository(dataInsert)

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
