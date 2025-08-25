package dto

type ResDownstreamJwt struct {
	UserId    string `json:"userId"`
	Token     string `json:"token"`
	ExpiredAt string `json:"expiredAt"`
}
