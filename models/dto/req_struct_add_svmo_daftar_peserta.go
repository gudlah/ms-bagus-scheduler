package dto

type ReqStructAddSvmoDaftarPeserta struct {
	Payload []PayloadReqStructAddSvmoDaftarPeserta `json:"payload"`
}

type PayloadReqStructAddSvmoDaftarPeserta struct {
	Id                 int    `json:"id"`
	BpIbu              string `json:"bpIbu"`
	Nama               string `json:"nama"`
	Email              string `json:"email"`
	HpPeserta          string `json:"hpPeserta"`
	Institusi          string `json:"institusi"`
	Jabatan            string `json:"jabatan"`
	Alamat             string `json:"alamat"`
	ContactPerson      string `json:"contactPerson"`
	ContactPersonEmail string `json:"contactPersonEmail"`
	ContactPersonTelp  string `json:"contactPersonTelp"`
	ContactPersonHp    string `json:"contactPersonHp"`
	StatusPembayaran   string `json:"statusPembayaran"`
	ScheduleHotel      string `json:"scheduleHotel"`
	StatusInvoice      string `json:"statusInvoice"`
	NamaEvent          string `json:"namaEvent"`
	TglEventStart      string `json:"tglEventStart"`
	Keterangan         string `json:"keterangan"`
	CreatedAt          string `json:"createdAt"`
}
