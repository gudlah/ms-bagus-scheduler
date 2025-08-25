package usecase_prcm

import "ms-sv-sim/models/dto"

type PrcmUsecase interface {
	GetPrcmDeliverableUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddPrcmDeliverableUsecase(kosong interface{}, bodyRequest dto.ReqStructAddPrcmDeliverable) (int, dto.Res)
}
