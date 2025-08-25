package entity

import "time"

type SvmoDaftarPeserta struct {
	Id                 int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	BpIbu              string    `gorm:"column:bp_ibu" json:"bpIbu"` // Sapaan seperti Bp/Ibu
	Nama               string    `gorm:"column:nama" json:"nama"`
	Email              string    `gorm:"column:email" json:"email"`
	HpPeserta          string    `gorm:"column:hp_peserta" json:"hpPeserta"`
	Institusi          string    `gorm:"column:institusi" json:"institusi"`
	Jabatan            string    `gorm:"column:jabatan" json:"jabatan"`
	Alamat             string    `gorm:"column:alamat" json:"alamat"`
	ContactPerson      string    `gorm:"column:contact_person" json:"contactPerson"`
	ContactPersonEmail string    `gorm:"column:contact_person_email" json:"contactPersonEmail"`
	ContactPersonTelp  string    `gorm:"column:contact_person_telp" json:"contactPersonTelp"`
	ContactPersonHp    string    `gorm:"column:contact_person_hp" json:"contactPersonHp"`
	StatusPembayaran   string    `gorm:"column:status_pembayaran" json:"statusPembayaran"`
	ScheduleHotel      string    `gorm:"column:schedule_hotel" json:"scheduleHotel"`
	StatusInvoice      string    `gorm:"column:status_invoice" json:"statusInvoice"`
	NamaEvent          string    `gorm:"column:nama_event" json:"namaEvent"`
	TglEventStart      time.Time `gorm:"column:tgl_event_start;type:date" json:"tglEventStart"`
	Keterangan         string    `gorm:"column:keterangan" json:"keterangan"`
	CreatedAt          time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SvmoDaftarPeserta) TableName() string {
	return "sim.SVMO_Daftar_Peserta"
}
