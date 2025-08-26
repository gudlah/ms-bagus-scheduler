package delivery_dtm

import (
	"ms-bagus-scheduler/usecase/usecase_dtm"

	"github.com/go-playground/validator/v10"
)

type DtmDeliveryImpl struct {
	DtmUsecase usecase_dtm.DtmUsecase
	Validate   *validator.Validate
}

func NewDtmDelivery(dtmUsecase usecase_dtm.DtmUsecase, validate *validator.Validate) DtmDelivery {
	return &DtmDeliveryImpl{
		DtmUsecase: dtmUsecase,
		Validate:   validate,
	}
}
