package usecase_svmo

import "ms-bagus-scheduler/models/dto"

type SvmoUsecase interface {
	GetSvmoEventUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (httpCode int, res dto.Res)
	AddSvmoEventUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoEvent) (httpCode int, res dto.Res)
	GetSvmoDaftarPesertaUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (httpCode int, res dto.Res)
	AddSvmoDaftarPesertaUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoDaftarPeserta) (httpCode int, res dto.Res)
	GetSvmoCheckOpsUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (httpCode int, res dto.Res)
	AddSvmoCheckOpsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoCheckOps) (httpCode int, res dto.Res)
}
