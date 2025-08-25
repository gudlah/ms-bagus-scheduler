package dto

type ReqStructAddDtmKompetensi struct {
	Payload []PayloadReqStructAddDtmKompetensi `json:"payload"`
}

type PayloadReqStructAddDtmKompetensi struct {
	Nama         string `json:"nama"`
	Nip          int    `json:"nip"`
	Role         string `json:"role"`
	LevelRole    string `json:"levelRole"`
	Skill        string `json:"skill"`
	LevelSkill   string `json:"levelSkill"`
	Tool         string `json:"tool"`
	LevelTool    string `json:"levelTool"`
	LinkEvidence string `json:"linkEvidence"`
	TglUpdate    string `json:"tglUpdate"`
}
