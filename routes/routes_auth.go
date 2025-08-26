package routes

import (
	"ms-bagus-scheduler/delivery/delivery_auth"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(routesEngine *gin.Engine, authDelivery delivery_auth.AuthDelivery, middleWareHandler gin.HandlerFunc) {
	authRoutes := routesEngine.Group("/auth")
	{
		authRoutes.POST("/login", authDelivery.LoginDelivery)

		protectedRoutes := authRoutes.Group("/").Use(middleWareHandler)
		{
			protectedRoutes.GET("/menus", authDelivery.GetMenusDelivery)
			protectedRoutes.POST("/user", authDelivery.GetSingleUserDelivery)
		}
	}
}
