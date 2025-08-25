package delivery_jwt

import (
	"ms-sv-sim/usecase/usecase_jwt"
)

type JwtDeliveryImpl struct {
	JwtUsecase usecase_jwt.JwtUsecase
}

func NewJwtDelivery(jwtUsecase usecase_jwt.JwtUsecase) JwtDelivery {
	return &JwtDeliveryImpl{
		JwtUsecase: jwtUsecase,
	}
}
