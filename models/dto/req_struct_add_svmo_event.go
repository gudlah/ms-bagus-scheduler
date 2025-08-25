package dto

type ReqStructAddSvmoEvent struct {
	Payload []PayloadReqStructAddSvmoEvent `json:"payload"`
}

type PayloadReqStructAddSvmoEvent struct {
	JenisEvent           string `json:"jenisEvent"`
	Inisiator            string `json:"inisiator"`
	Tema                 string `json:"tema"`
	JudulEvent           string `json:"judulEvent"`
	Speaker              string `json:"speaker"`
	StatusPembuatanFlyer string `json:"statusPembuatanFlyer"`
	JmlPenyusunanSesi    int    `json:"jmlPenyusunanSesi"`
	PenyebaranMarketing  string `json:"penyebaranMarketing"`
	IdentifikasiMateri   string `json:"identifikasiMateri"`
	TglAcaraStart        string `json:"tglAcaraStart"`
	TglAcaraStop         string `json:"tglAcaraStop"`
	Status               string `json:"status"`
	LinkKepuasanPeserta  string `json:"linkKepuasanPeserta"`
}
