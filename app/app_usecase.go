package app

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/usecase/usecase_auth"
	"ms-bagus-scheduler/usecase/usecase_dashboard"
	"ms-bagus-scheduler/usecase/usecase_dtm"
	"ms-bagus-scheduler/usecase/usecase_hrfin"
	"ms-bagus-scheduler/usecase/usecase_jwt"
	"ms-bagus-scheduler/usecase/usecase_pmo"
	"ms-bagus-scheduler/usecase/usecase_prcm"
	"ms-bagus-scheduler/usecase/usecase_svi"
	"ms-bagus-scheduler/usecase/usecase_svmo"
)

type UsecaseAppResult struct {
	JwtUsecase       usecase_jwt.JwtUsecase
	AuthUsecase      usecase_auth.AuthUsecase
	DashboardUsecase usecase_dashboard.DashboardUsecase
	DtmUsecase       usecase_dtm.DtmUsecase
	HrfinUsecase     usecase_hrfin.HrfinUsecase
	PmoUsecase       usecase_pmo.PmoUsecase
	PrcmUsecase      usecase_prcm.PrcmUsecase
	SviUsecase       usecase_svi.SviUsecase
	SvmoUsecase      usecase_svmo.SvmoUsecase
}

func UsecaseApp(konfigurasi dto.ServerConfig, repositoryApp RepositoryAppResult, secretKey dto.SecretKey) (result UsecaseAppResult) {
	jwtUsecase := usecase_jwt.NewJwtUsecase(konfigurasi, secretKey, repositoryApp.DatabaseRepository)

	result = UsecaseAppResult{
		JwtUsecase:       jwtUsecase,
		AuthUsecase:      usecase_auth.NewAuthUsecase(repositoryApp.DatabaseRepository, jwtUsecase),
		DashboardUsecase: usecase_dashboard.NewDashboardUsecase(repositoryApp.DatabaseRepository),
		DtmUsecase:       usecase_dtm.NewDtmUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
		HrfinUsecase:     usecase_hrfin.NewHrfinUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
		PmoUsecase:       usecase_pmo.NewPmoUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
		PrcmUsecase:      usecase_prcm.NewPrcmUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
		SviUsecase:       usecase_svi.NewSviUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
		SvmoUsecase:      usecase_svmo.NewSvmoUsecase(konfigurasi.Auth, repositoryApp.DatabaseRepository),
	}

	return
}
