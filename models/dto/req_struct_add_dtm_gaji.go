package dto

type ReqStructAddDtmGaji struct {
	Payload []PayloadReqStructAddDtmGaji `json:"payload"`
}

type PayloadReqStructAddDtmGaji struct {
	Nama        string  `json:"nama"`
	Nip         int     `json:"nip"`
	KontrakSd   string  `json:"kontrakSd"`
	GajiGross   float64 `json:"gajiGross"`
	GajiNet     float64 `json:"gajiNet"`
	Gaji13      float64 `json:"gaji13"`
	THR         float64 `json:"thr"`
	HonorProyek string  `json:"honorProyek"`
	Penjelasan  string  `json:"penjelasan"`
	BPJSTkKryw  float64 `json:"bpjsTkKryw"`
	BPJSKesKryw float64 `json:"bpjsKesKryw"`
	PPH21       float64 `json:"pph21"`
	LemburDrHr  float64 `json:"lemburDrHr"`
	Periode     string  `json:"periode"`
}
