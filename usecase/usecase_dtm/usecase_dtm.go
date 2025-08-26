package usecase_dtm

import "ms-bagus-scheduler/models/dto"

type DtmUsecase interface {
	GetDtmGajiUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	GetDtmGajiSingleUsecase(kosong interface{}, id int) (int, dto.Res)
	AddDtmGajiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmGaji) (int, dto.Res)
	EditDtmGajiUsecase(kosong interface{}, id int, bodyRequest dto.ReqStructEditDtmGaji) (int, dto.Res)
	DeleteDtmGajiUsecase(kosong interface{}, id int) (int, dto.Res)
	GetDtmKontrakTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmKontrakTalentUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmKontrakTalent) (int, dto.Res)
	GetDtmRekruitasiUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmRekruitasiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmRekruitasi) (int, dto.Res)
	GetDtmLogBookUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmLogBookUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmLogBook) (int, dto.Res)
	GetDtmLemburPresUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmLemburPresUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmLemburPres) (int, dto.Res)
	GetDtmMappingUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmMappingUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmMapping) (int, dto.Res)
	GetDtmKompetensiUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmKompetensiUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmKompetensi) (int, dto.Res)
	GetDtmRoleSkillToolsUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddDtmRoleSkillToolsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmRoleSkillTools) (int, dto.Res)
}
