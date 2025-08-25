package delivery_pmo

import "github.com/gin-gonic/gin"

type PmoDelivery interface {
	GetPmoTagihanProjectDelivery(ginContext *gin.Context)
	AddPmoTagihanProjectDelivery(ginContext *gin.Context)
	GetPmoTagihanTalentDelivery(ginContext *gin.Context)
	AddPmoTagihanTalentDelivery(ginContext *gin.Context)
}
