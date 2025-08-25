package dto

type ReqStructAddDtmLogBook struct {
	Payload []PayloadReqStructAddDtmLogBook `json:"payload"`
}

type PayloadReqStructAddDtmLogBook struct {
	NamaTalent           string  `json:"namaTalent"`
	Nip                  int     `json:"nip"`
	Role                 string  `json:"role"`
	NamaSingkatanProyek  string  `json:"namaSingkatanProyek"`
	Client               string  `json:"client"`
	HkCuti               int     `json:"hkCuti"`
	HkSakit              int     `json:"hkSakit"`
	HkWorkshop           int     `json:"hkWorkshop"`
	JmlHkMasuk           int     `json:"jmlHkMasuk"`
	Pic                  string  `json:"pic"`
	MaxHk                int     `json:"maxHk"`
	DeskripsiTotalLembur string  `json:"deskripsiTotalLembur"`
	TotalLemburJam       float64 `json:"totalLemburJam"`
	TotalLemburJamAcc    float64 `json:"totalLemburJamAcc"`
	SisaLogbookHk        string  `json:"sisaLogbookHk"`
	PointLogbook         int     `json:"pointLogbook"`
	TglPenyerahanLaporan string  `json:"tglPenyerahanLaporan"`
	TotalPointLogbook    int     `json:"totalPointLogbook"`
	TglWaDu              string  `json:"tglWaDu"`
	PointWaDu            int     `json:"pointWaDu"`
	TglModul             string  `json:"tglModul"`
	JudulModul           string  `json:"judulModul"`
	JmlSlide             int     `json:"jmlSlide"`
	PointModul           int     `json:"pointModul"`
	TotalPointPrestasi   int     `json:"totalPointPrestasi"`
	WawancaraOrang       int     `json:"wawancaraOrang"`
	TrainingJam          int     `json:"trainingJam"`
	Wawancara            int     `json:"wawancara"`
	Penilaian            int     `json:"penilaian"`
	Keterangan           string  `json:"keterangan"`
	Bulan                string  `json:"bulan"`
}
