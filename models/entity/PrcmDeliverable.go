package entity

import "time"

type PrcmDeliverable struct {
	Id               int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NoSpk            string    `gorm:"column:no_spk" json:"noSpk"`
	NamaPekerjaan    string    `gorm:"column:nama_pekerjaan" json:"namaPekerjaan"`
	Singkatan        string    `gorm:"column:singkatan" json:"singkatan"`
	DivisiClient     string    `gorm:"column:divisi_client" json:"divisiClient"`
	TglStart         time.Time `gorm:"column:tgl_start;type:date" json:"tglStart"`
	TglStop          time.Time `gorm:"column:tgl_stop;type:date" json:"tglStop"`
	NamaPm           string    `gorm:"column:nama_pm" json:"namaPm"`
	NamaTim          string    `gorm:"column:nama_tim" json:"namaTim"`
	DeliverableLink  string    `gorm:"column:deliverable_link" json:"deliverableLink"`
	AvailableAtSvbox string    `gorm:"column:available_at_svbox" json:"availableAtSvbox"`
	AvailableAtDrc   string    `gorm:"column:available_at_drc" json:"availableAtDrc"`
	AvailableAtKms   bool      `gorm:"column:available_at_kms" json:"availableAtKms"`
	AvailableAtApps  bool      `gorm:"column:available_at_apps" json:"availableAtApps"`
	StatusProyek     string    `gorm:"column:status_proyek" json:"statusProyek"`
	CreatedAt        time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (PrcmDeliverable) TableName() string {
	return "sim.PRCM_Deliverable"
}
