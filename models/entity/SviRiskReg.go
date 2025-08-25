package entity

import "time"

type SviRiskReg struct {
	Id                int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	RiskId            string    `gorm:"column:risk_id;primaryKey;autoIncrement;not null" json:"riskId"`
	Kategori          string    `gorm:"column:kategori" json:"kategori"`
	Rangkuman         string    `gorm:"column:rangkuman" json:"rangkuman"`
	Lokasi            string    `gorm:"column:lokasi" json:"lokasi"`
	Pemilik           string    `gorm:"column:pemilik" json:"pemilik"`
	KontrolEksisting  string    `gorm:"column:kontrol_eksisting" json:"kontrolEksisting"`
	Likelihood        int       `gorm:"column:likelihood" json:"likelihood"`
	Dampak            int       `gorm:"column:dampak" json:"dampak"`
	SkorAwal          int       `gorm:"column:skor_awal" json:"skorAwal"`
	TingkatAwal       string    `gorm:"column:tingkat_awal" json:"tingkatAwal"`
	PilihanPenanganan string    `gorm:"column:pilihan_penanganan" json:"pilihanPenanganan"`
	KontrolDiusulkan  string    `gorm:"column:kontrol_diusulkan" json:"kontrolDiusulkan"`
	LikelihoodPasca   int       `gorm:"column:likelihood_pasca" json:"likelihoodPasca"`
	DampakPasca       int       `gorm:"column:dampak_pasca" json:"dampakPasca"`
	SkorPasca         int       `gorm:"column:skor_pasca" json:"skorPasca"`
	TingkatPasca      string    `gorm:"column:tingkat_pasca" json:"tingkatPasca"`
	Keterangan        string    `gorm:"column:keterangan" json:"keterangan"`
	Referensi         string    `gorm:"column:referensi" json:"referensi"`
	CreatedAt         time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviRiskReg) TableName() string {
	return "sim.SVI_Risk_Reg"
}
