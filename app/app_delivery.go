package app

import (
	"ms-sv-sim/delivery/delivery_auth"
	"ms-sv-sim/delivery/delivery_dashboard"
	"ms-sv-sim/delivery/delivery_dtm"
	"ms-sv-sim/delivery/delivery_hrfin"
	"ms-sv-sim/delivery/delivery_jwt"
	"ms-sv-sim/delivery/delivery_pmo"
	"ms-sv-sim/delivery/delivery_prcm"
	"ms-sv-sim/delivery/delivery_svi"
	"ms-sv-sim/delivery/delivery_svmo"

	"github.com/go-playground/validator/v10"
)

type DeliveryAppResult struct {
	JwtDelivery       delivery_jwt.JwtDelivery
	AuthDelivery      delivery_auth.AuthDelivery
	DashboardDelivery delivery_dashboard.DashboardDelivery
	DtmDelivery       delivery_dtm.DtmDelivery
	HrfinDelivery     delivery_hrfin.HrfinDelivery
	PmoDelivery       delivery_pmo.PmoDelivery
	PrcmDelivery      delivery_prcm.PrcmDelivery
	SviDelivery       delivery_svi.SviDelivery
	SvmoDelivery      delivery_svmo.SvmoDelivery
}

func DeliveryApp(validatorInit *validator.Validate, usecaseApp UsecaseAppResult) (result DeliveryAppResult) {
	result = DeliveryAppResult{
		JwtDelivery:       delivery_jwt.NewJwtDelivery(usecaseApp.JwtUsecase),
		AuthDelivery:      delivery_auth.NewAuthDelivery(usecaseApp.AuthUsecase, validatorInit),
		DashboardDelivery: delivery_dashboard.NewDashboardDelivery(usecaseApp.DashboardUsecase),
		DtmDelivery:       delivery_dtm.NewDtmDelivery(usecaseApp.DtmUsecase, validatorInit),
		HrfinDelivery:     delivery_hrfin.NewHrfinDelivery(usecaseApp.HrfinUsecase, validatorInit),
		PmoDelivery:       delivery_pmo.NewPmoDelivery(usecaseApp.PmoUsecase, validatorInit),
		PrcmDelivery:      delivery_prcm.NewPrcmDelivery(usecaseApp.PrcmUsecase, validatorInit),
		SviDelivery:       delivery_svi.NewSviDelivery(usecaseApp.SviUsecase, validatorInit),
		SvmoDelivery:      delivery_svmo.NewSvmoDelivery(usecaseApp.SvmoUsecase, validatorInit),
	}

	return
}
