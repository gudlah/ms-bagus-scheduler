package usecase_auth

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
)

func (usecase *AuthUsecaseImpl) GetMenuUsecase(kosong interface{}, userId string) (httpCode int, res dto.Res) {
	dataOutput, err := usecase.GetMenuTypesAction(kosong, userId)
	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else {
		httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", dataOutput)
	}

	return
}
