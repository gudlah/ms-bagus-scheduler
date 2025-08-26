package routes

import (
	"ms-bagus-scheduler/delivery/delivery_svmo"

	"github.com/gin-gonic/gin"
)

func SvmoRoutes(routesEngine *gin.Engine, svmoDelivery delivery_svmo.SvmoDelivery, middleWareHandler gin.HandlerFunc) {
	svmoRoutes := routesEngine.Group("/svmo").Use(middleWareHandler)
	{
		svmoRoutes.POST("/event", svmoDelivery.GetSvmoEventDelivery)
		svmoRoutes.POST("/add-event", svmoDelivery.AddSvmoEventDelivery)
		svmoRoutes.POST("/daftar-peserta", svmoDelivery.GetSvmoDaftarPesertaDelivery)
		svmoRoutes.POST("/add-daftar-peserta", svmoDelivery.AddSvmoDaftarPesertaDelivery)
		svmoRoutes.POST("/check-ops", svmoDelivery.GetSvmoCheckOpsDelivery)
		svmoRoutes.POST("/add-check-ops", svmoDelivery.AddSvmoCheckOpsDelivery)
	}
}
