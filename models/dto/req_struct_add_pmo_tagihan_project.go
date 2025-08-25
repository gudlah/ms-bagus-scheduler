package dto

type ReqStructAddPmoTagihanProject struct {
	Payload []PayloadReqStructAddPmoTagihanProject `json:"payload"`
}

type PayloadReqStructAddPmoTagihanProject struct {
	NoSpk                 string  `json:"noSpk"`
	NamaPekerjaan         string  `json:"namaPekerjaan"`
	Singkatan             string  `json:"singkatan"`
	Client                string  `json:"client"`
	TglStart              string  `json:"tglStart"`
	TglStop               string  `json:"tglStop"`
	HargaDgPpn            float64 `json:"hargaDgPpn"`
	HargaTnpPpn           float64 `json:"hargaTnpPpn"`
	NoTermin              string  `json:"noTermin"`
	JmlTagihan            int     `json:"jmlTagihan"`
	TglTagihan            string  `json:"tglTagihan"`
	TglMasuk              string  `json:"tglMasuk"`
	Status                string  `json:"status"`
	Penjelasan            string  `json:"penjelasan"`
	SisaTerminBlmTertagih string  `json:"sisaTerminBlmTertagih"`
}
