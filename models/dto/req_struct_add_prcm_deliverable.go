package dto

type ReqStructAddPrcmDeliverable struct {
	Payload []PayloadReqStructAddPrcmDeliverable `json:"payload"`
}

type PayloadReqStructAddPrcmDeliverable struct {
	NoSpk            string `json:"noSpk"`
	NamaPekerjaan    string `json:"namaPekerjaan"`
	Singkatan        string `json:"singkatan"`
	DivisiClient     string `json:"divisiClient"`
	TglStart         string `json:"tglStart"`
	TglStop          string `json:"tglStop"`
	NamaPm           string `json:"namaPm"`
	NamaTim          string `json:"namaTim"`
	DeliverableLink  string `json:"deliverableLink"`
	AvailableAtSvbox string `json:"availableAtSvbox"`
	AvailableAtDrc   string `json:"availableAtDrc"`
	AvailableAtKms   bool   `json:"availableAtKms"`
	AvailableAtApps  bool   `json:"availableAtApps"`
	StatusProyek     string `json:"statusProyek"`
}
