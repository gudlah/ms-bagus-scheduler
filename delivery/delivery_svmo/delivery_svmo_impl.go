package delivery_svmo

import (
	"ms-bagus-scheduler/usecase/usecase_svmo"

	"github.com/go-playground/validator/v10"
)

type SvmoDeliveryImpl struct {
	SvmoUsecase usecase_svmo.SvmoUsecase
	Validate    *validator.Validate
}

func NewSvmoDelivery(svmoUsecase usecase_svmo.SvmoUsecase, validate *validator.Validate) SvmoDelivery {
	return &SvmoDeliveryImpl{
		SvmoUsecase: svmoUsecase,
		Validate:    validate,
	}
}
