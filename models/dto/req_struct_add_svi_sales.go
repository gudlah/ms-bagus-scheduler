package dto

type ReqStructAddSviSales struct {
	Payload []PayloadReqStructAddSviSales `json:"payload"`
}

type PayloadReqStructAddSviSales struct {
	NamaProyek             string `json:"namaProyek"`
	JenisProyek            string `json:"jenisProyek"`
	DivClient              string `json:"divClient"`
	DivisiSales            string `json:"divisiSales"`
	HasilFeasibilityProyek string `json:"hasilFeasibilityProyek"`
	LinkProTekNDokNonTek   string `json:"linkProTekNDokNonTek"`
	PicAwalSales           string `json:"picAwalSales"`
	PemetaanTim            string `json:"pemetaanTim"`
	TglSubmitProposal      string `json:"tglSubmitProposal"`
	Status                 string `json:"status"`
}
