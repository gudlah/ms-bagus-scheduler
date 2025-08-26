package routes

import (
	"ms-bagus-scheduler/delivery/delivery_svi"

	"github.com/gin-gonic/gin"
)

func SviRoutes(routesEngine *gin.Engine, sviDelivery delivery_svi.SviDelivery, middleWareHandler gin.HandlerFunc) {
	sviRoutes := routesEngine.Group("/svi").Use(middleWareHandler)
	{
		sviRoutes.POST("/project-monitoring", sviDelivery.GetSviProjectMonitoringDelivery)
		sviRoutes.POST("/add-project-monitoring", sviDelivery.AddSviProjectMonitoringDelivery)
		sviRoutes.POST("/daftar-karyawan", sviDelivery.GetSviDaftarKaryawanDelivery)
		sviRoutes.POST("/add-daftar-karyawan", sviDelivery.AddSviDaftarKaryawanDelivery)
		sviRoutes.POST("/manajemen-mutu", sviDelivery.GetSviManajemenMutuDelivery)
		sviRoutes.POST("/add-manajemen-mutu", sviDelivery.AddSviManajemenMutuDelivery)
		sviRoutes.POST("/sales", sviDelivery.GetSviSalesDelivery)
		sviRoutes.POST("/add-sales", sviDelivery.AddSviSalesDelivery)
		sviRoutes.POST("/bast", sviDelivery.GetSviBastDelivery)
		sviRoutes.POST("/add-bast", sviDelivery.AddSviBastDelivery)
		sviRoutes.POST("/risk-reg", sviDelivery.GetSviRiskRegDelivery)
		sviRoutes.POST("/add-risk-reg", sviDelivery.AddSviRiskRegDelivery)
	}
}
