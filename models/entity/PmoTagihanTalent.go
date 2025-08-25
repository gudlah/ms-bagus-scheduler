package entity

import "time"

type PmoTagihanTalent struct {
	Id                      int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama                    string    `gorm:"column:nama" json:"nama"`
	Nip                     int       `gorm:"column:nip" json:"nip"`
	RoleDiClient            string    `gorm:"column:role_di_client" json:"roleDiClient"`
	Role                    string    `gorm:"column:role" json:"role"`
	Tim                     string    `gorm:"column:tim" json:"tim"`
	DivisiClient            string    `gorm:"column:divisi_client" json:"divisiClient"`
	PicClient               string    `gorm:"column:pic_client" json:"picClient"`
	SingkatanProyek         string    `gorm:"column:singkatan_proyek" json:"singkatanProyek"`
	JmlTagihanMandaysPlan   float64   `gorm:"column:jml_tagihan_mandays_plan" json:"jmlTagihanMandaysPlan"`
	JmlTagihanMandaysActual float64   `gorm:"column:jml_tagihan_mandays_actual" json:"jmlTagihanMandaysActual"`
	Termin                  string    `gorm:"column:termin" json:"termin"`
	TglStartTermin          time.Time `gorm:"column:tgl_start_termin;type:date" json:"tglStartTermin"`
	TglStopTermin           time.Time `gorm:"column:tgl_stop_termin;type:date" json:"tglStopTermin"`
	BulanTagihan            time.Time `gorm:"column:bulan_tagihan;type:date" json:"bulanTagihan"`
	Status1                 time.Time `gorm:"column:status1" json:"status1"`
	Status2                 time.Time `gorm:"column:status2" json:"status2"`
	Penjelasan              string    `gorm:"column:penjelasan" json:"penjelasan"`
	CreatedAt               time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (PmoTagihanTalent) TableName() string {
	return "sim.PMO_Tagihan_Talent"
}
