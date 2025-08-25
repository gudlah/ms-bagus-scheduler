package entity

import "time"

type SviBast struct {
	Id                 int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NamaProyek         string    `gorm:"column:nama_proyek" json:"namaProyek"`
	LinkDeliveryProyek string    `gorm:"column:link_delivery_proyek" json:"linkDeliveryProyek"`
	StartDateProyek    time.Time `gorm:"column:start_date_proyek;type:date" json:"startDateProyek"`
	EndDateProyek      time.Time `gorm:"column:end_date_proyek;type:date" json:"endDateProyek"`
	ProjectManager     string    `gorm:"column:project_manager" json:"projectManager"`
	TanggalBast        time.Time `gorm:"column:tanggal_bast;type:date" json:"tanggalBast"`
	LinkBast           string    `gorm:"column:link_bast" json:"linkBast"`
	TanggalBak         time.Time `gorm:"column:tanggal_bak;type:date" json:"tanggalBak"`
	LinkBak            string    `gorm:"column:link_bak" json:"linkBak"`
	TanggalBap         time.Time `gorm:"column:tanggal_bap;type:date" json:"tanggalBap"`
	LinkBap            string    `gorm:"column:link_bap" json:"linkBap"`
	Status             string    `gorm:"column:status" json:"status"`
	CreatedAt          time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviBast) TableName() string {
	return "sim.SVI_BAST"
}
