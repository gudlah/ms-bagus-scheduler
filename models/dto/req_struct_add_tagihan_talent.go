package dto

type ReqStructAddPmoTagihanTalent struct {
	Payload []PayloadReqStructAddPmoTagihanTalent `json:"payload"`
}

type PayloadReqStructAddPmoTagihanTalent struct {
	Id                      int     `json:"id"`
	Nama                    string  `json:"nama"`
	Nip                     int     `json:"nip"`
	RoleDiClient            string  `json:"roleDiClient"`
	Role                    string  `json:"role"`
	Tim                     string  `json:"tim"`
	DivisiClient            string  `json:"divisiClient"`
	PicClient               string  `json:"picClient"`
	SingkatanProyek         string  `json:"singkatanProyek"`
	JmlTagihanMandaysPlan   float64 `json:"jmlTagihanMandaysPlan"`
	JmlTagihanMandaysActual float64 `json:"jmlTagihanMandaysActual"`
	Termin                  string  `json:"termin"`
	TglStartTermin          string  `json:"tglStartTermin"`
	TglStopTermin           string  `json:"tglStopTermin"`
	BulanTagihan            string  `json:"bulanTagihan"`
	Status1                 string  `json:"status1"`
	Status2                 string  `json:"status2"`
	Penjelasan              string  `json:"penjelasan"`
}
