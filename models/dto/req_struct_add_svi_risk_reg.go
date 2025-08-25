package dto

type ReqStructAddSviRiskReg struct {
	Payload []PayloadReqStructAddSviRiskReg `json:"payload"`
}

type PayloadReqStructAddSviRiskReg struct {
	RiskId            string `json:"riskId"`
	Kategori          string `json:"kategori"`
	Rangkuman         string `json:"rangkuman"`
	Lokasi            string `json:"lokasi"`
	Pemilik           string `json:"pemilik"`
	KontrolEksisting  string `json:"kontrolEksisting"`
	Likelihood        int    `json:"likelihood"`
	Dampak            int    `json:"dampak"`
	SkorAwal          int    `json:"skorAwal"`
	TingkatAwal       string `json:"tingkatAwal"`
	PilihanPenanganan string `json:"pilihanPenanganan"`
	KontrolDiusulkan  string `json:"kontrolDiusulkan"`
	LikelihoodPasca   int    `json:"likelihoodPasca"`
	DampakPasca       int    `json:"dampakPasca"`
	SkorPasca         int    `json:"skorPasca"`
	TingkatPasca      string `json:"tingkatPasca"`
	Keterangan        string `json:"keterangan"`
	Referensi         string `json:"referensi"`
}
