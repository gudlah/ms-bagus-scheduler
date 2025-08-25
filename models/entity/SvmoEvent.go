package entity

import "time"

type SvmoEvent struct {
	Id                   int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	JenisEvent           string    `gorm:"column:jenis_event" json:"jenisEvent"`
	Inisiator            string    `gorm:"column:inisiator" json:"inisiator"`
	Tema                 string    `gorm:"column:tema" json:"tema"`
	JudulEvent           string    `gorm:"column:judul_event" json:"judulEvent"`
	Speaker              string    `gorm:"column:speaker" json:"speaker"`
	StatusPembuatanFlyer string    `gorm:"column:status_pembuatan_flyer" json:"statusPembuatanFlyer"`
	JmlPenyusunanSesi    int       `gorm:"column:jml_penyusunan_sesi" json:"jmlPenyusunanSesi"`
	PenyebaranMarketing  string    `gorm:"column:penyebaran_marketing" json:"penyebaranMarketing"`
	IdentifikasiMateri   string    `gorm:"column:identifikasi_materi" json:"identifikasiMateri"`
	TglAcaraStart        time.Time `gorm:"column:tgl_acara_start;type:date" json:"tglAcaraStart"`
	TglAcaraStop         time.Time `gorm:"column:tgl_acara_stop;type:date" json:"tglAcaraStop"`
	Status               string    `gorm:"column:status" json:"status"`
	LinkKepuasanPeserta  string    `gorm:"column:link_kepuasan_peserta" json:"linkKepuasanPeserta"`
	CreatedAt            time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SvmoEvent) TableName() string {
	return "sim.SVMO_Event"
}
