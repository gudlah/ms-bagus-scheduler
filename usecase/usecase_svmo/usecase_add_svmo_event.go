package usecase_svmo

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SvmoUsecaseImpl) AddSvmoEventUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoEvent) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SvmoEvent, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SvmoEvent{
				JenisEvent:           request.JenisEvent,
				Inisiator:            request.Inisiator,
				Tema:                 request.Tema,
				JudulEvent:           request.JudulEvent,
				Speaker:              request.Speaker,
				StatusPembuatanFlyer: request.StatusPembuatanFlyer,
				JmlPenyusunanSesi:    request.JmlPenyusunanSesi,
				PenyebaranMarketing:  request.PenyebaranMarketing,
				IdentifikasiMateri:   request.IdentifikasiMateri,
				TglAcaraStart:        helpers.StringToTime(request.TglAcaraStart),
				TglAcaraStop:         helpers.StringToTime(request.TglAcaraStop),
				Status:               request.Status,
				LinkKepuasanPeserta:  request.LinkKepuasanPeserta,
				CreatedAt:            sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSvmoEventRepository(dataInsert)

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
