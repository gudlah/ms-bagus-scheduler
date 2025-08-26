package usecase_auth

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
)

func (usecase *AuthUsecaseImpl) GetSingleUserUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamGetSingleUser) (httpCode int, res dto.Res) {
	dataUser, err := usecase.DatabaseRepository.GetUserByUserIdRepository(bodyRequest.UserId)
	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else if dataUser.UserId == "" {
		httpCode, res = helpers.ResSuccess(false, "1003", "User not found", kosong)
	} else {
		httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", dataUser)
	}

	return
}
