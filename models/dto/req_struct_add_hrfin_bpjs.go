package dto

type ReqStructAddHrfinBpjs struct {
	Payload []PayloadReqStructAddHrfinBpjs `json:"payload"`
}

type PayloadReqStructAddHrfinBpjs struct {
	Nama         string  `json:"nama"`
	Nip          int     `json:"nip"`
	BpjsTkTotal  float64 `json:"bpjsTkTotal"`
	BpjsKesTotal float64 `json:"bpjsKesTotal"`
	Bulan        string  `json:"bulan"`
}
