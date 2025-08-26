package usecase_pmo

import "ms-bagus-scheduler/models/dto"

type PmoUsecase interface {
	GetPmoTagihanProjectUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddPmoTagihanProjectUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPmoTagihanProject) (int, dto.Res)
	GetPmoTagihanTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddPmoTagihanTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPmoTagihanTalent) (int, dto.Res)
}
