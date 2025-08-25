package entity

import "time"

type DtmMapping struct {
	Id                  int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama                string    `gorm:"column:nama" json:"nama"`
	Nip                 int       `gorm:"column:nip" json:"nip"`
	Role                string    `gorm:"column:role" json:"role"`
	Tim                 string    `gorm:"column:tim" json:"tim"`
	DivisiClient        string    `gorm:"column:divisi_client" json:"divisiClient"`
	Bulan               time.Time `gorm:"column:bulan" json:"bulan"`
	NamaSingkatanProyek string    `gorm:"column:nama_singkatan_proyek" json:"namaSingkatanProyek"`
	CreatedAt           time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmMapping) TableName() string {
	return "sim.DTM_Mapping"
}
