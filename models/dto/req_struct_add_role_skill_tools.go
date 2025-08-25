package dto

type ReqStructAddDtmRoleSkillTools struct {
	Payload []PayloadReqStructAddDtmRoleSkillTools `json:"payload"`
}

type PayloadReqStructAddDtmRoleSkillTools struct {
	Nama       string `json:"nama"`
	Nip        int    `json:"nip"`
	Role       string `json:"role"`
	LevelRole  string `json:"levelRole"`
	Skillset   string `json:"skillset"`
	LevelSkill string `json:"levelSkill"`
	Tool       string `json:"tool"`
	LevelTool  string `json:"levelTool"`
	TglUpdate  string `json:"tglUpdate"`
}
