package dto

type ReqStructAddDtmRekruitasi struct {
	Payload []PayloadReqStructAddDtmRekruitasi `json:"payload"`
}

type PayloadReqStructAddDtmRekruitasi struct {
	Nama                string `json:"nama"`
	Nip                 int    `json:"nip"`
	Nik                 string `json:"nik"`
	Role                string `json:"role"`
	PlatformRekrutasi   string `json:"platformRekrutasi"`
	NilaiTpa            int    `json:"nilaiTpa"`
	NilaiTestKompetensi int    `json:"nilaiTestKompetensi"`
	NilaiLiveCoding     int    `json:"nilaiLiveCoding"`
	NilaiWawancara      int    `json:"nilaiWawancara"`
	KetikCepat          int    `json:"ketikCepat"`
	SKCK                string `json:"skck"`
	CekSosmed           string `json:"cekSosmed"`
	NilaiDU             int    `json:"nilaiDu"`
	StatusLulus         string `json:"statusLulus"`
	LinkCV              string `json:"linkCv"`
	Catatan             string `json:"catatan"`
}
