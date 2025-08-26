package routes

import (
	"ms-bagus-scheduler/delivery/delivery_hrfin"

	"github.com/gin-gonic/gin"
)

func HrfinRoutes(routesEngine *gin.Engine, hrfinDelivery delivery_hrfin.HrfinDelivery, middleWareHandler gin.HandlerFunc) {
	hrfinRoutes := routesEngine.Group("/hrfin").Use(middleWareHandler)
	{
		hrfinRoutes.POST("/bpjs", hrfinDelivery.GetHrfinBpjsDelivery)
		hrfinRoutes.POST("/add-bpjs", hrfinDelivery.AddHrfinBpjsDelivery)
		hrfinRoutes.POST("/rekening", hrfinDelivery.GetHrfinRekeningDelivery)
		hrfinRoutes.POST("/add-rekening", hrfinDelivery.AddHrfinRekeningDelivery)
		hrfinRoutes.POST("/aset-di-talent", hrfinDelivery.GetHrfinAsetDiTalentDelivery)
		hrfinRoutes.POST("/add-aset-di-talent", hrfinDelivery.AddHrfinAsetDiTalentDelivery)
	}
}
