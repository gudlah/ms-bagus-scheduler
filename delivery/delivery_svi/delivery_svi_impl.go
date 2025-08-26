package delivery_svi

import (
	"ms-bagus-scheduler/usecase/usecase_svi"

	"github.com/go-playground/validator/v10"
)

type SviDeliveryImpl struct {
	SviUsecase usecase_svi.SviUsecase
	Validate   *validator.Validate
}

func NewSviDelivery(sviUsecase usecase_svi.SviUsecase, validate *validator.Validate) SviDelivery {
	return &SviDeliveryImpl{
		SviUsecase: sviUsecase,
		Validate:   validate,
	}
}
