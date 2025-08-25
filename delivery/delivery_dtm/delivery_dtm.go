package delivery_dtm

import "github.com/gin-gonic/gin"

type DtmDelivery interface {
	GetDtmGajiDelivery(ginContext *gin.Context)
	GetDtmGajiSingleDelivery(ginContext *gin.Context)
	AddDtmGajiDelivery(ginContext *gin.Context)
	EditDtmGajiDelivery(ginContext *gin.Context)
	DeleteDtmGajiDelivery(ginContext *gin.Context)
	GetDtmKontrakTalentDelivery(ginContext *gin.Context)
	AddDtmKontrakTalentDelivery(ginContext *gin.Context)
	GetDtmRekruitasiDelivery(ginContext *gin.Context)
	AddDtmRekruitasiDelivery(ginContext *gin.Context)
	GetDtmLogBookDelivery(ginContext *gin.Context)
	AddDtmLogBookDelivery(ginContext *gin.Context)
	GetDtmLemburPresDelivery(ginContext *gin.Context)
	AddDtmLemburPresDelivery(ginContext *gin.Context)
	GetDtmMappingDelivery(ginContext *gin.Context)
	AddDtmMappingDelivery(ginContext *gin.Context)
	GetDtmKompetensiDelivery(ginContext *gin.Context)
	AddDtmKompetensiDelivery(ginContext *gin.Context)
	GetDtmRoleSkillToolsDelivery(ginContext *gin.Context)
	AddDtmRoleSkillToolsDelivery(ginContext *gin.Context)
}
