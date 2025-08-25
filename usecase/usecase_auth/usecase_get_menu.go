package usecase_auth

import (
	"ms-sv-sim/helpers"
	"ms-sv-sim/models/dto"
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
