package dto

type ReqStructAddHrfinRekening struct {
	Payload []PayloadReqStructAddHrfinRekening `json:"payload"`
}

type PayloadReqStructAddHrfinRekening struct {
	NamaTalent string `json:"namaTalent"`
	Nip        int    `json:"nip"`
	NoRekening string `json:"noRekening"`
	Bank       string `json:"bank"`
}
