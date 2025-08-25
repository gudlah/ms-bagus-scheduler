package delivery_dashboard

import "github.com/gin-gonic/gin"

type DashboardDelivery interface {
	GetDataDashboardDelivery(ginContext *gin.Context)
}
