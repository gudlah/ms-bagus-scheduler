package entity

import "time"

type DtmKontrakTalent struct {
	Id           int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama         string    `gorm:"column:nama" json:"nama"`
	Nip          int       `gorm:"column:nip;unique" json:"nip"`
	Nik          string    `gorm:"column:nik" json:"nik"`
	StatusNikah  string    `gorm:"column:status_nikah" json:"statusNikah"`
	NoKontrak    string    `gorm:"column:no_kontrak" json:"noKontrak"`
	TglStart     time.Time `gorm:"column:tgl_start" json:"tglStart"`
	TglStop      time.Time `gorm:"column:tgl_stop" json:"tglStop"`
	JenisKontrak string    `gorm:"column:jenis_kontrak" json:"jenisKontrak"`
	TglInput     time.Time `gorm:"column:tgl_input" json:"tglInput"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmKontrakTalent) TableName() string {
	return "sim.DTM_Kontrak_Talent"
}
