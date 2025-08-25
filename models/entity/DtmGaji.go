package entity

import "time"

type DtmGaji struct {
	Id          int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama        string    `gorm:"column:nama" json:"nama"`
	Nip         int       `gorm:"column:nip;not null" json:"nip"`
	KontrakSd   time.Time `gorm:"column:kontrak_sd;type:date" json:"kontrakSd"`
	GajiGross   float64   `gorm:"column:gaji_gross" json:"gajiGross"`
	GajiNet     float64   `gorm:"column:gaji_net" json:"gajiNet"`
	Gaji13      float64   `gorm:"column:gaji_13" json:"gaji13"`
	THR         float64   `gorm:"column:thr" json:"thr"`
	HonorProyek string    `gorm:"column:honor_proyek" json:"honorProyek"`
	Penjelasan  string    `gorm:"column:penjelasan" json:"penjelasan"`
	BPJSTkKryw  float64   `gorm:"column:bpjs_tk_kryw" json:"bpjsTkKryw"`
	BPJSKesKryw float64   `gorm:"column:bpjs_kes_kryw" json:"bpjsKesKryw"`
	PPH21       float64   `gorm:"column:pph_21" json:"pph21"`
	LemburDrHr  float64   `gorm:"column:lembur_drHR" json:"lemburDrHr"`
	Periode     time.Time `gorm:"column:periode;type:date" json:"periode"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmGaji) TableName() string {
	return "sim.DTM_Gaji"
}
