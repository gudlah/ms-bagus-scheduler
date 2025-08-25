package dto

type ReqStructAddSviBast struct {
	Payload []PayloadReqStructAddSviBast `json:"payload"`
}

type PayloadReqStructAddSviBast struct {
	NamaProyek         string `json:"namaProyek"`
	LinkDeliveryProyek string `json:"linkDeliveryProyek"`
	StartDateProyek    string `json:"startDateProyek"`
	EndDateProyek      string `json:"endDateProyek"`
	ProjectManager     string `json:"projectManager"`
	TanggalBast        string `json:"tanggalBast"`
	LinkBast           string `json:"linkBast"`
	TanggalBak         string `json:"tanggalBak"`
	LinkBak            string `json:"linkBak"`
	TanggalBap         string `json:"tanggalBap"`
	LinkBap            string `json:"linkBap"`
	Status             string `json:"status"`
}
