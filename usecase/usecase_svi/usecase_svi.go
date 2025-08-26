package usecase_svi

import "ms-bagus-scheduler/models/dto"

type SviUsecase interface {
	GetSviProjectMonitoringUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddSviProjectMonitoringUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviProjectMonitoring) (int, dto.Res)
	GetSviDaftarKaryawanUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddSviDaftarKaryawanUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviDaftarKaryawan) (int, dto.Res)
	GetSviManajemenMutuUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddSviManajemenMutuUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviManajemenMutu) (int, dto.Res)
	GetSviSalesUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddSviSalesUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviSales) (int, dto.Res)
	GetSviBastUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (int, dto.Res)
	AddSviBastUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviBast) (int, dto.Res)
	GetSviRiskRegUsecase(kosong interface{}, bodyRequest dto.ReqStructPaginationGeneral) (httpCode int, res dto.Res)
	AddSviRiskRegUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviRiskReg) (httpCode int, res dto.Res)
}
