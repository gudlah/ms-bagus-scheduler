package usecase_hrfin

import "ms-bagus-scheduler/models/dto"

type HrfinUsecase interface {
	GetHrfinBpjsUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddHrfinBpjsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinBpjs) (int, dto.Res)
	GetHrfinRekeningUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddHrfinRekeningUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinRekening) (int, dto.Res)
	GetHrfinAsetDiTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddHrfinAsetDiTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddHrfinAsetDiTalent) (int, dto.Res)
}
