package dto

type ReqDownstreamValidateToken struct {
	Token string `json:"token" validate:"required"`
}
