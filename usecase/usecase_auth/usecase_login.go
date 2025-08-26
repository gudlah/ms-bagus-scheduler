package usecase_auth

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	"golang.org/x/crypto/bcrypt"
)

func (usecase *AuthUsecaseImpl) LoginUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamLogin) (httpCode int, res dto.Res) {
	dataUser, err := usecase.DatabaseRepository.GetUserByEmailRepository(bodyRequest.Email)

	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else if dataUser.UserId == "" {
		httpCode, res = helpers.ResSuccess(false, "1003", "Email address not registered", kosong)
	} else {
		err = bcrypt.CompareHashAndPassword([]byte(dataUser.UserPassword), []byte(bodyRequest.Password))

		if err != nil {
			httpCode, res = helpers.ResInvalidCredential(kosong)
		} else {
			data, err := usecase.JwtUsecase.GenerateJwtUsecase(dataUser.UserId, bodyRequest.RememberMe)
			if err != nil {
				httpCode, res = helpers.ResGeneralSystemError(kosong)
			} else {
				httpCode, res = helpers.ResSuccess(true, "0000", "Successfully login", data)
			}
		}
	}

	return
}
