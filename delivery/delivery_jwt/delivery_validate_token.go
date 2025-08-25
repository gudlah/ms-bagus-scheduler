package delivery_jwt

func (delivery *JwtDeliveryImpl) ValidateTokenDelivery(signedToken string) (userId string, err error) {
	userId, err = delivery.JwtUsecase.ValidateTokenUsecase(signedToken)

	return
}
