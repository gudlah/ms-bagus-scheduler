package routes

import (
	"ms-bagus-scheduler/app"
	"ms-bagus-scheduler/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Routes(paramRoutes app.DeliveryAppResult) (routesEngine *gin.Engine) {
	routesEngine = gin.Default()

	routesEngine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	middlewareHandler := middleware.JwtAuth(paramRoutes.JwtDelivery)

	AuthRoutes(routesEngine, paramRoutes.AuthDelivery, middlewareHandler)
	DashboardRoutes(routesEngine, paramRoutes.DashboardDelivery, middlewareHandler)
	DtmRoutes(routesEngine, paramRoutes.DtmDelivery, middlewareHandler)
	HrfinRoutes(routesEngine, paramRoutes.HrfinDelivery, middlewareHandler)
	PmoRoutes(routesEngine, paramRoutes.PmoDelivery, middlewareHandler)
	PrcmRoutes(routesEngine, paramRoutes.PrcmDelivery, middlewareHandler)
	SviRoutes(routesEngine, paramRoutes.SviDelivery, middlewareHandler)
	SvmoRoutes(routesEngine, paramRoutes.SvmoDelivery, middlewareHandler)

	routesEngine.NoRoute(paramRoutes.AuthDelivery.PageNotFoundDelivery)

	return
}
