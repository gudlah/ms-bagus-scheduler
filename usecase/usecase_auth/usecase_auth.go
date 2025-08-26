package usecase_auth

import "ms-bagus-scheduler/models/dto"

type AuthUsecase interface {
	GetMenuUsecase(kosong interface{}, userId string) (int, dto.Res)
	LoginUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamLogin) (int, dto.Res)
	GetSingleUserUsecase(kosong interface{}, bodyRequest dto.ReqDownstreamGetSingleUser) (int, dto.Res)
}
