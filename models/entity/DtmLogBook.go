package entity

import "time"

type DtmLogBook struct {
	Id                   int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	NamaTalent           string    `gorm:"column:nama_talent" json:"namaTalent"`
	Nip                  int       `gorm:"column:nip;not null" json:"nip"`
	Role                 string    `gorm:"column:role" json:"role"`
	NamaSingkatanProyek  string    `gorm:"column:nama_singkatan_proyek" json:"namaSingkatanProyek"`
	Client               string    `gorm:"column:client" json:"client"`
	HkCuti               int       `gorm:"column:hk_cuti" json:"hkCuti"`
	HkSakit              int       `gorm:"column:hk_sakit" json:"hkSakit"`
	HkWorkshop           int       `gorm:"column:hk_workshop" json:"hkWorkshop"`
	JmlHkMasuk           int       `gorm:"column:jml_hk_masuk" json:"jmlHkMasuk"`
	Pic                  string    `gorm:"column:pic" json:"pic"`
	MaxHk                int       `gorm:"column:max_hk" json:"maxHk"`
	DeskripsiTotalLembur string    `gorm:"column:deskripsi_total_lembur" json:"deskripsiTotalLembur"`
	TotalLemburJam       float64   `gorm:"column:total_lembur_jam" json:"totalLemburJam"`
	TotalLemburJamAcc    float64   `gorm:"column:total_lembur_jam_acc" json:"totalLemburJamAcc"`
	SisaLogbookHk        string    `gorm:"column:sisa_logbook_hk" json:"sisaLogbookHk"`
	PointLogbook         int       `gorm:"column:point_logbook" json:"pointLogbook"`
	TglPenyerahanLaporan string    `gorm:"column:tgl_penyerahan_laporan;type:date" json:"tglPenyerahanLaporan"`
	TotalPointLogbook    int       `gorm:"column:total_point_logbook" json:"totalPointLogbook"`
	TglWaDu              time.Time `gorm:"column:tgl_wa_du;type:date" json:"tglWaDu"`
	PointWaDu            int       `gorm:"column:point_wa_du" json:"pointWaDu"`
	TglModul             time.Time `gorm:"column:tgl_modul;type:date" json:"tglModul"`
	JudulModul           string    `gorm:"column:judul_modul" json:"judulModul"`
	JmlSlide             int       `gorm:"column:jml_slide" json:"jmlSlide"`
	PointModul           int       `gorm:"column:point_modul" json:"pointModul"`
	TotalPointPrestasi   int       `gorm:"column:total_point_prestasi" json:"totalPointPrestasi"`
	WawancaraOrang       int       `gorm:"column:wawancara_orang" json:"wawancaraOrang"`
	TrainingJam          int       `gorm:"column:training_jam" json:"trainingJam"`
	Wawancara            int       `gorm:"column:wawancara" json:"wawancara"`
	Penilaian            int       `gorm:"column:penilaian" json:"penilaian"`
	Keterangan           string    `gorm:"column:keterangan" json:"keterangan"`
	Bulan                time.Time `gorm:"column:bulan;type:date" json:"bulan"`
	CreatedAt            time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (DtmLogBook) TableName() string {
	return "sim.DTM_Log_book"
}
