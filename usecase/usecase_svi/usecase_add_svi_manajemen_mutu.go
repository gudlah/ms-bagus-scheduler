package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviManajemenMutuUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviManajemenMutu) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviManajemenMutu, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviManajemenMutu{
				Divisi:                 request.Divisi,
				Mutu:                   request.Mutu,
				Target:                 request.Target,
				Satuan:                 request.Satuan,
				CapaianBulanan:         request.CapaianBulanan,
				Bulan:                  helpers.StringToTime(request.Bulan),
				AgregasiCapaianTahunan: request.AgregasiCapaianTahunan,
				Tahun:                  request.Tahun,
				PassMutu:               request.PassMutu,
				LinkEvidence:           request.LinkEvidence,
				Deskripsi:              request.Deskripsi,
				CreatedAt:              sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviManajemenMutuRepository(dataInsert)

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
