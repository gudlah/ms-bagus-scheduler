package delivery_auth

import "github.com/gin-gonic/gin"

type AuthDelivery interface {
	PageNotFoundDelivery(ginContext *gin.Context)
	GetMenusDelivery(ginContext *gin.Context)
	LoginDelivery(ginContext *gin.Context)
	GetSingleUserDelivery(ginContext *gin.Context)
}
