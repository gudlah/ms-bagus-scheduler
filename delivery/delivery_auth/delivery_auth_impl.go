package delivery_auth

import (
	"ms-bagus-scheduler/usecase/usecase_auth"

	"github.com/go-playground/validator/v10"
)

type AuthDeliveryImpl struct {
	AuthUsecase usecase_auth.AuthUsecase
	Validate    *validator.Validate
}

func NewAuthDelivery(authUsecase usecase_auth.AuthUsecase, validate *validator.Validate) AuthDelivery {
	return &AuthDeliveryImpl{
		AuthUsecase: authUsecase,
		Validate:    validate,
	}
}
