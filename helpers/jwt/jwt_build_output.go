package helpers

import (
	"ms-bagus-scheduler/models/dto"
	"time"
)

func BuildOutputJWT(token, userId string, durasi time.Duration) dto.ResDownstreamJwt {
	layout := "2006-01-02 15:04:05 MST"
	expiredAt := time.Now().Add(durasi).Format(layout)
	return dto.ResDownstreamJwt{
		UserId:    userId,
		Token:     token,
		ExpiredAt: expiredAt,
	}
}
