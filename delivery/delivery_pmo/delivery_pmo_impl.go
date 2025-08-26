package delivery_pmo

import (
	"ms-bagus-scheduler/usecase/usecase_pmo"

	"github.com/go-playground/validator/v10"
)

type PmoDeliveryImpl struct {
	PmoUsecase usecase_pmo.PmoUsecase
	Validate   *validator.Validate
}

func NewPmoDelivery(pmoUsecase usecase_pmo.PmoUsecase, validate *validator.Validate) PmoDelivery {
	return &PmoDeliveryImpl{
		PmoUsecase: pmoUsecase,
		Validate:   validate,
	}
}
