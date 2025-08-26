package usecase_svmo

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SvmoUsecaseImpl) AddSvmoDaftarPesertaUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoDaftarPeserta) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SvmoDaftarPeserta, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SvmoDaftarPeserta{
				BpIbu:              request.BpIbu,
				Nama:               request.Nama,
				Email:              request.Email,
				HpPeserta:          request.HpPeserta,
				Institusi:          request.Institusi,
				Jabatan:            request.Jabatan,
				Alamat:             request.Alamat,
				ContactPerson:      request.ContactPerson,
				ContactPersonEmail: request.ContactPersonEmail,
				ContactPersonTelp:  request.ContactPersonTelp,
				ContactPersonHp:    request.ContactPersonHp,
				StatusPembayaran:   request.StatusPembayaran,
				ScheduleHotel:      request.ScheduleHotel,
				StatusInvoice:      request.StatusInvoice,
				NamaEvent:          request.NamaEvent,
				TglEventStart:      helpers.StringToTime(request.TglEventStart),
				Keterangan:         request.Keterangan,
				CreatedAt:          sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSvmoDaftarPesertaRepository(dataInsert)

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
