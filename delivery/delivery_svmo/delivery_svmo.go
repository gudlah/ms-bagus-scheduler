package delivery_svmo

import "github.com/gin-gonic/gin"

type SvmoDelivery interface {
	GetSvmoEventDelivery(ginContext *gin.Context)
	AddSvmoEventDelivery(ginContext *gin.Context)
	GetSvmoDaftarPesertaDelivery(ginContext *gin.Context)
	AddSvmoDaftarPesertaDelivery(ginContext *gin.Context)
	GetSvmoCheckOpsDelivery(ginContext *gin.Context)
	AddSvmoCheckOpsDelivery(ginContext *gin.Context)
}
