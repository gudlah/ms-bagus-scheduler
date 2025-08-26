package routes

import (
	"ms-bagus-scheduler/delivery/delivery_pmo"

	"github.com/gin-gonic/gin"
)

func PmoRoutes(routesEngine *gin.Engine, pmoDelivery delivery_pmo.PmoDelivery, middleWareHandler gin.HandlerFunc) {
	pmoRoutes := routesEngine.Group("/pmo").Use(middleWareHandler)
	{
		pmoRoutes.POST("/tagihan-project", pmoDelivery.GetPmoTagihanProjectDelivery)
		pmoRoutes.POST("/add-tagihan-project", pmoDelivery.AddPmoTagihanProjectDelivery)
		pmoRoutes.POST("/tagihan-talent", pmoDelivery.GetPmoTagihanTalentDelivery)
		pmoRoutes.POST("/add-tagihan-talent", pmoDelivery.AddPmoTagihanTalentDelivery)
	}
}
