package usecase_hrfin

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *HrfinUsecaseImpl) AddHrfinAsetDiTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinAsetDiTalent) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.HrfinAsetDiTalent, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.HrfinAsetDiTalent{
				Nama:                  request.Nama,
				Nip:                   request.Nip,
				NamaAset:              request.NamaAset,
				Spesifikasi:           request.Spesifikasi,
				TglPembelian:          helpers.StringToTime(request.TglPembelian),
				StatusKondisiAset:     request.StatusKondisiAset,
				TglPenyerahanKeTalent: helpers.StringToTime(request.TglPenyerahanKeTalent),
				TglPengembalianKeSv:   helpers.StringToTime(request.TglPengembalianKeSv),
				StafPenerima:          request.StafPenerima,
				LokasiAset:            request.LokasiAset,
				LinkBast:              request.LinkBast,
				CreatedAt:             sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertHrfinAsetDiTalentRepository(dataInsert)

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
