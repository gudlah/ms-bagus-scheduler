package usecase_dtm

import (
	"ms-sv-sim/helpers"
	"ms-sv-sim/models/dto"
	"ms-sv-sim/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmRoleSkillToolsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmRoleSkillTools) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmRoleSkillTools, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmRoleSkillTools{
				Nama:       request.Nama,
				Nip:        request.Nip,
				Role:       request.Role,
				LevelRole:  request.LevelRole,
				Skillset:   request.Skillset,
				LevelSkill: request.LevelSkill,
				Tool:       request.Tool,
				LevelTool:  request.LevelTool,
				TglUpdate:  helpers.StringToTime(request.TglUpdate),
				CreatedAt:  sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmRoleSkillToolsRepository(dataInsert)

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
