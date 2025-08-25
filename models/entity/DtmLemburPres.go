package entity

import "time"

type DtmLemburPres struct {
	Id         int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama       string    `gorm:"column:nama" json:"nama"`
	Nip        int       `gorm:"column:nip;not null" json:"nip"`
	NoRekening string    `gorm:"column:no_rekening" json:"noRekening"`
	Total      float64   `gorm:"column:total" json:"total"`
	Bank       string    `gorm:"column:bank" json:"bank"`
	Keterangan string    `gorm:"column:keterangan" json:"keterangan"`
	Status     string    `gorm:"column:status" json:"status"`
	TglTrf     time.Time `gorm:"column:tgl_trf;type:date" json:"tglTrf"`
	Bulan      time.Time `gorm:"column:bulan;type:date" json:"bulan"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmLemburPres) TableName() string {
	return "sim.DTM_Lembur_Pres"
}
