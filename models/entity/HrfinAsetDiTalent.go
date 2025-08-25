package entity

import "time"

type HrfinAsetDiTalent struct {
	Id                    int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama                  string    `gorm:"column:nama" json:"nama"`
	Nip                   string    `gorm:"column:nip" json:"nip"`
	NamaAset              string    `gorm:"column:nama_aset" json:"namaAset"`
	Spesifikasi           string    `gorm:"column:spesifikasi" json:"spesifikasi"`
	TglPembelian          time.Time `gorm:"column:tgl_pembelian;type:date" json:"tglPembelian"`
	StatusKondisiAset     string    `gorm:"column:status_kondisi_aset" json:"statusKondisiAset"`
	TglPenyerahanKeTalent time.Time `gorm:"column:tgl_penyerahan_ke_talent;type:date" json:"tglPenyerahanKeTalent"`
	TglPengembalianKeSv   time.Time `gorm:"column:tgl_pengembalian_ke_sv;type:date" json:"tglPengembalianKeSv"`
	StafPenerima          string    `gorm:"column:staf_penerima" json:"stafPenerima"`
	LokasiAset            string    `gorm:"column:lokasi_aset" json:"lokasiAset"`
	LinkBast              string    `gorm:"column:link_bast" json:"linkBast"`
	CreatedAt             time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (HrfinAsetDiTalent) TableName() string {
	return "sim.HRFIN_Aset_di_Talent"
}
