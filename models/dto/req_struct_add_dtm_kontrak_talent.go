package dto

type ReqStructAddDtmKontrakTalent struct {
	Payload []PayloadReqStructAddDtmKontrakTalent `json:"payload"`
}

type PayloadReqStructAddDtmKontrakTalent struct {
	Nama         string `json:"nama"`
	Nip          int    `json:"nip"`
	Nik          string `json:"nik"`
	StatusNikah  string `json:"statusNikah"`
	NoKontrak    string `json:"noKontrak"`
	TglStart     string `json:"tglStart"`
	TglStop      string `json:"tglStop"`
	JenisKontrak string `json:"jenisKontrak"`
	TglInput     string `json:"tglInput"`
}
