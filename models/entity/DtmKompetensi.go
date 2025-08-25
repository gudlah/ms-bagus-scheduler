package entity

import "time"

type DtmKompetensi struct {
	Id           int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama         string    `gorm:"column:nama" json:"nama"`
	Nip          int       `gorm:"column:nip" json:"nip"`
	Role         string    `gorm:"column:role" json:"role"`
	LevelRole    string    `gorm:"column:level_role" json:"levelRole"`
	Skill        string    `gorm:"column:skill" json:"skill"`
	LevelSkill   string    `gorm:"column:level_skill" json:"levelSkill"`
	Tool         string    `gorm:"column:tool" json:"tool"`
	LevelTool    string    `gorm:"column:level_tool" json:"levelTool"`
	LinkEvidence string    `gorm:"column:link_evidence" json:"linkEvidence"`
	TglUpdate    time.Time `gorm:"column:tgl_update" json:"tglUpdate"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmKompetensi) TableName() string {
	return "sim.DTM_Kompetensi"
}
