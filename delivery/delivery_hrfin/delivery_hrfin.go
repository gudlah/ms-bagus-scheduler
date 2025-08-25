package delivery_hrfin

import "github.com/gin-gonic/gin"

type HrfinDelivery interface {
	GetHrfinBpjsDelivery(ginContext *gin.Context)
	AddHrfinBpjsDelivery(ginContext *gin.Context)
	GetHrfinRekeningDelivery(ginContext *gin.Context)
	AddHrfinRekeningDelivery(ginContext *gin.Context)
	GetHrfinAsetDiTalentDelivery(ginContext *gin.Context)
	AddHrfinAsetDiTalentDelivery(ginContext *gin.Context)
}
