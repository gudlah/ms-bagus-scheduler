package dto

type ReqStructAddDtmMapping struct {
	Payload []PayloadReqStructAddDtmMapping `json:"payload"`
}

type PayloadReqStructAddDtmMapping struct {
	Nama                string `json:"nama"`
	Nip                 int    `json:"nip"`
	Role                string `json:"role"`
	Tim                 string `json:"tim"`
	DivisiClient        string `json:"divisiClient"`
	Bulan               string `json:"bulan"`
	NamaSingkatanProyek string `json:"namaSingkatanProyek"`
}
