package entity

import "time"

type SviManajemenMutu struct {
	Id                     int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Divisi                 string    `gorm:"column:divisi" json:"divisi"`
	Mutu                   string    `gorm:"column:mutu" json:"mutu"`
	Target                 string    `gorm:"column:target" json:"target"`
	Satuan                 string    `gorm:"column:satuan" json:"satuan"`
	CapaianBulanan         string    `gorm:"column:capaian_bulanan" json:"capaianBulanan"`
	Bulan                  time.Time `gorm:"column:bulan;type:date" json:"bulan"`
	AgregasiCapaianTahunan string    `gorm:"column:agregasi_capaian_tahunan" json:"agregasiCapaianTahunan"`
	Tahun                  int       `gorm:"column:tahun" json:"tahun"`
	PassMutu               bool      `gorm:"column:pass_mutu" json:"passMutu"`
	LinkEvidence           string    `gorm:"column:link_evidence" json:"linkEvidence"`
	Deskripsi              string    `gorm:"column:deskripsi" json:"deskripsi"`
	CreatedAt              time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviManajemenMutu) TableName() string {
	return "sim.SVI_Manajemen_Mutu"
}
