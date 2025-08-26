package routes

import (
	"ms-bagus-scheduler/delivery/delivery_prcm"

	"github.com/gin-gonic/gin"
)

func PrcmRoutes(routesEngine *gin.Engine, prcmDelivery delivery_prcm.PrcmDelivery, middleWareHandler gin.HandlerFunc) {
	prcmRoutes := routesEngine.Group("/prcm").Use(middleWareHandler)
	{
		prcmRoutes.POST("/deliverable", prcmDelivery.GetPrcmDeliverableDelivery)
		prcmRoutes.POST("/add-deliverable", prcmDelivery.AddPrcmDeliverableDelivery)
	}
}
