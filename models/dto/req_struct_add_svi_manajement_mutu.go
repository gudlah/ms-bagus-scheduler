package dto

type ReqStructAddSviManajemenMutu struct {
	Payload []PayloadReqStructAddSviManajemenMutu `json:"payload"`
}

type PayloadReqStructAddSviManajemenMutu struct {
	Divisi                 string `json:"divisi"`
	Mutu                   string `json:"mutu"`
	Target                 string `json:"target"`
	Satuan                 string `json:"satuan"`
	CapaianBulanan         string `json:"capaianBulanan"`
	Bulan                  string `json:"bulan"`
	AgregasiCapaianTahunan string `json:"agregasiCapaianTahunan"`
	Tahun                  int    `json:"tahun"`
	PassMutu               bool   `json:"passMutu"`
	LinkEvidence           string `json:"linkEvidence"`
	Deskripsi              string `json:"deskripsi"`
}
