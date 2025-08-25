package delivery_svi

import "github.com/gin-gonic/gin"

type SviDelivery interface {
	GetSviProjectMonitoringDelivery(ginContext *gin.Context)
	AddSviProjectMonitoringDelivery(ginContext *gin.Context)
	GetSviDaftarKaryawanDelivery(ginContext *gin.Context)
	AddSviDaftarKaryawanDelivery(ginContext *gin.Context)
	GetSviManajemenMutuDelivery(ginContext *gin.Context)
	AddSviManajemenMutuDelivery(ginContext *gin.Context)
	GetSviSalesDelivery(ginContext *gin.Context)
	AddSviSalesDelivery(ginContext *gin.Context)
	GetSviBastDelivery(ginContext *gin.Context)
	AddSviBastDelivery(ginContext *gin.Context)
	GetSviRiskRegDelivery(ginContext *gin.Context)
	AddSviRiskRegDelivery(ginContext *gin.Context)
}
