package delivery_prcm

import "github.com/gin-gonic/gin"

type PrcmDelivery interface {
	GetPrcmDeliverableDelivery(ginContext *gin.Context)
	AddPrcmDeliverableDelivery(ginContext *gin.Context)
}
