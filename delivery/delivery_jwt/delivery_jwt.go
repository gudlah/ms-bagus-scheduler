package delivery_jwt

type JwtDelivery interface {
	ValidateTokenDelivery(signedToken string) (userId string, err error)
}
