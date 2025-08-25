package entity

import "time"

type SviSales struct {
	Id                     int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NamaProyek             string    `gorm:"column:nama_proyek" json:"namaProyek"`
	JenisProyek            string    `gorm:"column:jenis_proyek" json:"jenisProyek"`
	DivClient              string    `gorm:"column:div_client" json:"divClient"`
	DivisiSales            string    `gorm:"column:divisi_sales" json:"divisiSales"`
	HasilFeasibilityProyek string    `gorm:"column:hasil_feasibility_proyek" json:"hasilFeasibilityProyek"`
	LinkProTekNDokNonTek   string    `gorm:"column:link_pro_tek_n_dok_non_tek" json:"linkProTekNDokNonTek"`
	PicAwalSales           string    `gorm:"column:pic_awal_sales" json:"picAwalSales"`
	PemetaanTim            string    `gorm:"column:pemetaan_tim" json:"pemetaanTim"`
	TglSubmitProposal      time.Time `gorm:"column:tgl_submit_proposal;type:date" json:"tglSubmitProposal"`
	Status                 string    `gorm:"column:status" json:"status"`
	CreatedAt              time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviSales) TableName() string {
	return "sim.SVI_Sales"
}
