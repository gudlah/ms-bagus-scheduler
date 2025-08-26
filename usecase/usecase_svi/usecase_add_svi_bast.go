package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviBastUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviBast) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviBast, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviBast{
				NamaProyek:         request.NamaProyek,
				LinkDeliveryProyek: request.LinkDeliveryProyek,
				StartDateProyek:    helpers.StringToTime(request.StartDateProyek),
				EndDateProyek:      helpers.StringToTime(request.EndDateProyek),
				ProjectManager:     request.ProjectManager,
				TanggalBast:        helpers.StringToTime(request.TanggalBast),
				LinkBast:           request.LinkBast,
				TanggalBak:         helpers.StringToTime(request.TanggalBak),
				LinkBak:            request.LinkBak,
				TanggalBap:         helpers.StringToTime(request.TanggalBap),
				LinkBap:            request.LinkBap,
				Status:             request.Status,
				CreatedAt:          sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviBastRepository(dataInsert)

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
