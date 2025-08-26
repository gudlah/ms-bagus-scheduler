package delivery_hrfin

import (
	"ms-bagus-scheduler/usecase/usecase_hrfin"

	"github.com/go-playground/validator/v10"
)

type HrfinDeliveryImpl struct {
	HrfinUsecase usecase_hrfin.HrfinUsecase
	Validate     *validator.Validate
}

func NewHrfinDelivery(hrfinUsecase usecase_hrfin.HrfinUsecase, validate *validator.Validate) HrfinDelivery {
	return &HrfinDeliveryImpl{
		HrfinUsecase: hrfinUsecase,
		Validate:     validate,
	}
}
