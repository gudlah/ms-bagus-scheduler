package entity

import "time"

type PmoTagihanProject struct {
	Id                    int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NoSpk                 string    `gorm:"column:no_spk" json:"noSpk"`
	NamaPekerjaan         string    `gorm:"column:nama_pekerjaan" json:"namaPekerjaan"`
	Singkatan             string    `gorm:"column:singkatan" json:"singkatan"`
	Client                string    `gorm:"column:client" json:"client"`
	TglStart              time.Time `gorm:"column:tgl_start;type:date" json:"tglStart"`
	TglStop               time.Time `gorm:"column:tgl_stop;type:date" json:"tglStop"`
	HargaDgPpn            float64   `gorm:"column:harga_dg_ppn" json:"hargaDgPpn"`
	HargaTnpPpn           float64   `gorm:"column:harga_tnp_ppn" json:"hargaTnpPpn"`
	NoTermin              string    `gorm:"column:no_termin" json:"noTermin"`
	JmlTagihan            int       `gorm:"column:jml_tagihan" json:"jmlTagihan"`
	TglTagihan            time.Time `gorm:"column:tgl_tagihan;type:date" json:"tglTagihan"`
	TglMasuk              time.Time `gorm:"column:tgl_masuk;type:date" json:"tglMasuk"`
	Status                string    `gorm:"column:status" json:"status"`
	Penjelasan            string    `gorm:"column:penjelasan" json:"penjelasan"`
	SisaTerminBlmTertagih string    `gorm:"column:sisa_termin_blm_tertagih" json:"sisaTerminBlmTertagih"`
	CreatedAt             time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (PmoTagihanProject) TableName() string {
	return "sim.PMO_Tagihan_Project"
}
