package routes

import (
	"ms-bagus-scheduler/delivery/delivery_dtm"

	"github.com/gin-gonic/gin"
)

func DtmRoutes(routesEngine *gin.Engine, dtmDelivery delivery_dtm.DtmDelivery, middleWareHandler gin.HandlerFunc) {
	dtmRoutes := routesEngine.Group("/dtm").Use(middleWareHandler)
	{
		dtmRoutes.POST("/gaji", dtmDelivery.GetDtmGajiDelivery)
		dtmRoutes.GET("/gaji/:id", dtmDelivery.GetDtmGajiSingleDelivery)
		dtmRoutes.POST("/add-gaji", dtmDelivery.AddDtmGajiDelivery)
		dtmRoutes.PUT("/gaji/:id", dtmDelivery.EditDtmGajiDelivery)
		dtmRoutes.DELETE("/gaji/:id", dtmDelivery.DeleteDtmGajiDelivery)
		dtmRoutes.POST("/kontrak-talent", dtmDelivery.GetDtmKontrakTalentDelivery)
		dtmRoutes.POST("/add-kontrak-talent", dtmDelivery.AddDtmKontrakTalentDelivery)
		dtmRoutes.POST("/rekruitasi", dtmDelivery.GetDtmRekruitasiDelivery)
		dtmRoutes.POST("/add-rekruitasi", dtmDelivery.AddDtmRekruitasiDelivery)
		dtmRoutes.POST("/logbook", dtmDelivery.GetDtmLogBookDelivery)
		dtmRoutes.POST("/add-logbook", dtmDelivery.AddDtmLogBookDelivery)
		dtmRoutes.POST("/lembur-pres", dtmDelivery.GetDtmLemburPresDelivery)
		dtmRoutes.POST("/add-lembur-pres", dtmDelivery.AddDtmLemburPresDelivery)
		dtmRoutes.POST("/mapping", dtmDelivery.GetDtmMappingDelivery)
		dtmRoutes.POST("/add-mapping", dtmDelivery.AddDtmMappingDelivery)
		dtmRoutes.POST("/kompetensi", dtmDelivery.GetDtmKompetensiDelivery)
		dtmRoutes.POST("/add-kompetensi", dtmDelivery.AddDtmKompetensiDelivery)
		dtmRoutes.POST("/role-skill-tools", dtmDelivery.GetDtmRoleSkillToolsDelivery)
		dtmRoutes.POST("/add-role-skill-tools", dtmDelivery.AddDtmRoleSkillToolsDelivery)
	}
}
