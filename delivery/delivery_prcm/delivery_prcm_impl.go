package delivery_prcm

import (
	"ms-bagus-scheduler/usecase/usecase_prcm"

	"github.com/go-playground/validator/v10"
)

type PrcmDeliveryImpl struct {
	PrcmUsecase usecase_prcm.PrcmUsecase
	Validate    *validator.Validate
}

func NewPrcmDelivery(prcmUsecase usecase_prcm.PrcmUsecase, validate *validator.Validate) PrcmDelivery {
	return &PrcmDeliveryImpl{
		PrcmUsecase: prcmUsecase,
		Validate:    validate,
	}
}
