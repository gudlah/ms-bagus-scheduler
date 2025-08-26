package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

type DatabaseRepository interface {
	GetCountTabelRepository(namaTabel string) (jumlah int64, err error)
	GetDtmGajiRepository(limit, offset int) ([]entity.DtmGaji, error)
	GetDtmGajiPaginationRepository() (int, error)
	GetDtmGajiByIdRepository(id int) (entity.DtmGaji, error)
	InsertDtmGajiRepository(data []entity.DtmGaji) error
	UpdateDtmGajiRepository(id int, data entity.DtmGaji) error
	DeleteDtmGajiRepository(id int) error
	GetDtmKontrakTalenRepository(limit, offset int) ([]entity.DtmKontrakTalent, error)
	GetDtmKontrakTalentPaginationRepository() (int, error)
	InsertDtmKontrakTalentRepository(data []entity.DtmKontrakTalent) error
	GetDtmRekruitasiRepository(limit, offset int) ([]entity.DtmRekruitasi, error)
	GetDtmRekruitasiPaginationRepository() (int, error)
	InsertDtmRekruitasiRepository(data []entity.DtmRekruitasi) error
	GetDtmLogBookRepository(limit, offset int) ([]entity.DtmLogBook, error)
	GetDtmLogBookPaginationRepository() (int, error)
	InsertDtmLogBookRepository(data []entity.DtmLogBook) error
	GetDtmLemburPresRepository(limit, offset int) ([]entity.DtmLemburPres, error)
	GetDtmLemburPresPaginationRepository() (int, error)
	InsertDtmLemburPresRepository(data []entity.DtmLemburPres) error
	GetDtmMappingRepository(limit, offset int) ([]entity.DtmMapping, error)
	GetDtmMappingPaginationRepository() (int, error)
	InsertDtmMappingRepository(data []entity.DtmMapping) error
	GetDtmKompetensiRepository(limit, offset int) ([]entity.DtmKompetensi, error)
	GetDtmKompetensiPaginationRepository() (int, error)
	InsertDtmKompetensiRepository(data []entity.DtmKompetensi) error
	GetDtmRoleSkillToolsRepository(limit, offset int) ([]entity.DtmRoleSkillTools, error)
	GetDtmRoleSkillToolsPaginationRepository() (int, error)
	InsertDtmRoleSkillToolsRepository(data []entity.DtmRoleSkillTools) error
	GetHrfinBpjsRepository(limit, offset int) ([]entity.HrfinBpjs, error)
	GetHrfinBpjsPaginationRepository() (int, error)
	InsertHrfinBpjsRepository(data []entity.HrfinBpjs) error
	GetHrfinRekeningRepository(limit, offset int) ([]entity.HrfinRekening, error)
	GetHrfinRekeningPaginationRepository() (int, error)
	InsertHrfinRekeningRepository(data []entity.HrfinRekening) error
	GetHrfinAsetDiTalentRepository(limit, offset int) ([]entity.HrfinAsetDiTalent, error)
	GetHrfinAsetDiTalentPaginationRepository() (int, error)
	InsertHrfinAsetDiTalentRepository(data []entity.HrfinAsetDiTalent) error
	GetPmoTagihanProjectRepository(limit, offset int) ([]entity.PmoTagihanProject, error)
	GetPmoTagihanProjectPaginationRepository() (int, error)
	InsertPmoTagihanProjectRepository(data []entity.PmoTagihanProject) error
	GetPmoTagihanTalentRepository(limit, offset int) ([]entity.PmoTagihanTalent, error)
	GetPmoTagihanTalentPaginationRepository() (int, error)
	InsertPmoTagihanTalentRepository(data []entity.PmoTagihanTalent) error
	GetPrcmDeliverableRepository(limit, offset int) ([]entity.PrcmDeliverable, error)
	GetPrcmDeliverablePaginationRepository() (int, error)
	InsertPrcmDeliverableRepository(data []entity.PrcmDeliverable) error
	GetSviProjectMonitoringRepository(limit, offset int) ([]entity.SviProjectMonitoring, error)
	GetSviProjectMonitoringPaginationRepository() (int, error)
	InsertSviProjectMonitoringRepository(data []entity.SviProjectMonitoring) error
	GetSviDaftarKaryawanRepository(limit, offset int) ([]entity.SviDaftarKaryawan, error)
	GetSviDaftarKaryawanPaginationRepository() (int, error)
	InsertSviDaftarKaryawanRepository(data []entity.SviDaftarKaryawan) error
	GetSviManajemenMutuRepository(limit, offset int) ([]entity.SviManajemenMutu, error)
	GetSviManajemenMutuPaginationRepository() (int, error)
	InsertSviManajemenMutuRepository(data []entity.SviManajemenMutu) error
	GetSviSalesRepository(limit, offset int) ([]entity.SviSales, error)
	GetSviSalesPaginationRepository() (int, error)
	InsertSviSalesRepository(data []entity.SviSales) error
	GetSviBastRepository(limit, offset int) ([]entity.SviBast, error)
	GetSviBastPaginationRepository() (int, error)
	InsertSviBastRepository(data []entity.SviBast) error
	GetSviRiskRegRepository(limit, offset int) ([]entity.SviRiskReg, error)
	GetSviRiskRegPaginationRepository() (int, error)
	InsertSviRiskRegRepository(data []entity.SviRiskReg) error
	GetSvmoEventRepository(limit, offset int) ([]entity.SvmoEvent, error)
	GetSvmoEventPaginationRepository() (int, error)
	InsertSvmoEventRepository(data []entity.SvmoEvent) error
	GetSvmoDaftarPesertaRepository(limit, offset int) ([]entity.SvmoDaftarPeserta, error)
	GetSvmoDaftarPesertaPaginationRepository() (int, error)
	InsertSvmoDaftarPesertaRepository(data []entity.SvmoDaftarPeserta) error
	GetSvmoCheckOpsRepository(limit, offset int) ([]entity.SvmoCheckOps, error)
	GetSvmoCheckOpsPaginationRepository() (int, error)
	InsertSvmoCheckOpsRepository(data []entity.SvmoCheckOps) error
	GetUserByEmailRepository(email string) (entity.User, error)
	GetMenuTypesRepository(userId string) (res []entity.MenuTypes, err error)
	GetMenusRepository(userId string, menuTypeId int) (res []entity.Menus, err error)
	GetSubMenusRepository(userId string, menuId int) (res []entity.SubMenus, err error)
	GetUserByUserIdRepository(userId string) (res entity.User, err error)
}
