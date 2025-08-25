package entity

import "time"

type DtmRekruitasi struct {
	Id                  int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama                string    `gorm:"column:nama" json:"nama"`
	Nip                 int       `gorm:"column:nip;not null" json:"nip"`
	Nik                 string    `gorm:"column:nik" json:"nik"`
	Role                string    `gorm:"column:role" json:"role"`
	PlatformRekrutasi   string    `gorm:"column:platform_rekrutasi" json:"platformRekrutasi"`
	NilaiTpa            int       `gorm:"column:nilai_tpa" json:"nilaiTpa"`
	NilaiTestKompetensi int       `gorm:"column:nilai_test_kompetensi" json:"nilaiTestKompetensi"`
	NilaiLiveCoding     int       `gorm:"column:nilai_live_coding" json:"nilaiLiveCoding"`
	NilaiWawancara      int       `gorm:"column:nilai_wawancara" json:"nilaiWawancara"`
	KetikCepat          int       `gorm:"column:ketik_cepat" json:"ketikCepat"`
	SKCK                string    `gorm:"column:skck" json:"skck"`
	CekSosmed           string    `gorm:"column:cek_sosmed" json:"cekSosmed"`
	NilaiDU             int       `gorm:"column:nilai_du" json:"nilaiDu"`
	StatusLulus         string    `gorm:"column:status_lulus" json:"statusLulus"`
	LinkCV              string    `gorm:"column:link_cv" json:"linkCv"`
	Catatan             string    `gorm:"column:catatan" json:"catatan"`
	CreatedAt           time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmRekruitasi) TableName() string {
	return "sim.DTM_Rekruitasi"
}
