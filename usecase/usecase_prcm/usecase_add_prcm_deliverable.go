package usecase_prcm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *PrcmUsecaseImpl) AddPrcmDeliverableUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPrcmDeliverable) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.PrcmDeliverable, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.PrcmDeliverable{
				NoSpk:            request.NoSpk,
				NamaPekerjaan:    request.NamaPekerjaan,
				Singkatan:        request.Singkatan,
				DivisiClient:     request.DivisiClient,
				TglStart:         helpers.StringToTime(request.TglStart),
				TglStop:          helpers.StringToTime(request.TglStop),
				NamaPm:           request.NamaPm,
				NamaTim:          request.NamaTim,
				DeliverableLink:  request.DeliverableLink,
				AvailableAtSvbox: request.AvailableAtSvbox,
				AvailableAtDrc:   request.AvailableAtDrc,
				AvailableAtKms:   request.AvailableAtKms,
				AvailableAtApps:  request.AvailableAtApps,
				StatusProyek:     request.StatusProyek,
				CreatedAt:        sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertPrcmDeliverableRepository(dataInsert)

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
