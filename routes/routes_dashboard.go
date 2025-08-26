package routes

import (
	"ms-bagus-scheduler/delivery/delivery_dashboard"

	"github.com/gin-gonic/gin"
)

func DashboardRoutes(routesEngine *gin.Engine, dashboardDelivery delivery_dashboard.DashboardDelivery, middleWareHandler gin.HandlerFunc) {
	dashboardRoutes := routesEngine.Group("/dashboard").Use(middleWareHandler)
	{
		dashboardRoutes.GET("", dashboardDelivery.GetDataDashboardDelivery)
	}
}
