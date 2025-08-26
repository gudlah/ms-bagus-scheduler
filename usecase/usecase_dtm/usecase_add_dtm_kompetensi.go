package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmKompetensiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmKompetensi) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmKompetensi, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmKompetensi{
				Nama:         request.Nama,
				Nip:          request.Nip,
				Role:         request.Role,
				LevelRole:    request.LevelRole,
				Skill:        request.Skill,
				Tool:         request.Tool,
				LevelTool:    request.LevelTool,
				LinkEvidence: request.LinkEvidence,
				TglUpdate:    helpers.StringToTime(request.TglUpdate),
				CreatedAt:    sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmKompetensiRepository(dataInsert)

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
