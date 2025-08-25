package entity

import "time"

type HrfinBpjs struct {
	Id           int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama         string    `gorm:"column:nama" json:"nama"`
	Nip          int       `gorm:"column:nip;not null" json:"nip"`
	BpjsTkTotal  float64   `gorm:"column:bpjs_tk_total" json:"bpjsTkTotal"`
	BpjsKesTotal float64   `gorm:"column:bpjs_kes_total" json:"bpjsKesTotal"`
	Bulan        time.Time `gorm:"column:bulan;type:date" json:"bulan"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (HrfinBpjs) TableName() string {
	return "sim.HRFIN_BPJS"
}
