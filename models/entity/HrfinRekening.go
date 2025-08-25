package entity

import "time"

type HrfinRekening struct {
	Id         int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NamaTalent string    `gorm:"column:nama_talent" json:"namaTalent"`
	Nip        int       `gorm:"column:nip;not null" json:"nip"`
	NoRekening string    `gorm:"column:no_rekening" json:"noRekening"`
	Bank       string    `gorm:"column:bank" json:"bank"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (HrfinRekening) TableName() string {
	return "sim.HRFIN_Rekening"
}
