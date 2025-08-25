package dto

type ReqStructAddHrfinAsetDiTalent struct {
	Payload []PayloadReqStructAddHrfinAsetDiTalent `json:"payload"`
}

type PayloadReqStructAddHrfinAsetDiTalent struct {
	Nama                  string `json:"nama"`
	Nip                   string `json:"nip"`
	NamaAset              string `json:"namaAset"`
	Spesifikasi           string `json:"spesifikasi"`
	TglPembelian          string `json:"tglPembelian"`
	StatusKondisiAset     string `json:"statusKondisiAset"`
	TglPenyerahanKeTalent string `json:"tglPenyerahanKeTalent"`
	TglPengembalianKeSv   string `json:"tglPengembalianKeSv"`
	StafPenerima          string `json:"stafPenerima"`
	LokasiAset            string `json:"lokasiAset"`
	LinkBast              string `json:"linkBast"`
}
