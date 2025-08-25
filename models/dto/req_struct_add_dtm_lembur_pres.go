package dto

type ReqStructAddDtmLemburPres struct {
	Payload []PayloadReqStructAddDtmLemburPres `json:"payload"`
}

type PayloadReqStructAddDtmLemburPres struct {
	Nama       string  `json:"nama"`
	Nip        int     `json:"nip"`
	NoRekening string  `json:"noRekening"`
	Total      float64 `json:"total"`
	Bank       string  `json:"bank"`
	Keterangan string  `json:"keterangan"`
	Status     string  `json:"status"`
	TglTrf     string  `json:"tglTrf"`
	Bulan      string  `json:"bulan"`
}
