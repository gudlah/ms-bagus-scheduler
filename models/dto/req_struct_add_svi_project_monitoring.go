package dto

type ReqStructAddSviProjectMonitoring struct {
	Payload []PayloadReqStructAddSviProjectMonitoring `json:"payload"`
}

type PayloadReqStructAddSviProjectMonitoring struct {
	TglSpk                       string  `json:"tglSpk"`
	NoSpk                        string  `json:"noSpk"`
	NamaPekerjaan                string  `json:"namaPekerjaan"`
	Link                         string  `json:"link"`
	NamaDoc                      string  `json:"namaDoc"`
	NamaSingkatanProyek          string  `json:"namaSingkatanProyek"`
	DivisiClient                 string  `json:"divisiClient"`
	PmSvi                        string  `json:"pmSvi"`
	PicClient                    string  `json:"picClient"`
	TglStart                     string  `json:"tglStart"`
	TglStop                      string  `json:"tglStop"`
	DurasiKeSkrg                 int     `json:"durasiKeSkrg"`
	JmlBlnProyek                 int     `json:"jmlBlnProyek"`
	HargaDgPpn                   float64 `json:"hargaDgPpn"`
	HargaTnpPpn                  float64 `json:"hargaTnpPpn"`
	JumlahTim                    int     `json:"jumlahTim"`
	RatePlan                     float64 `json:"ratePlan"`
	KategoriPlan                 string  `json:"kategoriPlan"`
	RateActual                   float64 `json:"rateActual"`
	KategoriActual               string  `json:"kategoriActual"`
	Tim                          string  `json:"tim"`
	StatusProject                string  `json:"statusProject"`
	JmlTermin                    int     `json:"jmlTermin"`
	TerminTerbayar               int     `json:"terminTerbayar"`
	SisaTerminBlmTerbayar        int     `json:"sisaTerminBlmTerbayar"`
	StatusTerminTerakhir         string  `json:"statusTerminTerakhir"`
	NoAddProyek                  string  `json:"noAddProyek"`
	TerminAdd                    int     `json:"terminAdd"`
	HasilSurveyKepuasanPelanggan string  `json:"hasilSurveyKepuasanPelanggan"`
	LinkSurveyKepuasanPelanggan  string  `json:"linkSurveyKepuasanPelanggan"`
}
