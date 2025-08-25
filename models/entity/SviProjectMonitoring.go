package entity

import "time"

type SviProjectMonitoring struct {
	Id                           int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	TglSpk                       time.Time `gorm:"column:tgl_spk;type:date" json:"tglSpk"`
	NoSpk                        string    `gorm:"column:no_spk;unique" json:"noSpk"`
	NamaPekerjaan                string    `gorm:"column:nama_pekerjaan" json:"namaPekerjaan"`
	Link                         string    `gorm:"column:link" json:"link"`
	NamaDoc                      string    `gorm:"column:nama_doc" json:"namaDoc"`
	NamaSingkatanProyek          string    `gorm:"column:nama_singkatan_proyek;unique" json:"namaSingkatanProyek"`
	DivisiClient                 string    `gorm:"column:divisi_client" json:"divisiClient"`
	PmSvi                        string    `gorm:"column:pm_svi" json:"pmSvi"`
	PicClient                    string    `gorm:"column:pic_client" json:"picClient"`
	TglStart                     time.Time `gorm:"column:tgl_start;type:date" json:"tglStart"`
	TglStop                      time.Time `gorm:"column:tgl_stop;type:date" json:"tglStop"`
	DurasiKeSkrg                 int       `gorm:"column:durasi_ke_skrg" json:"durasiKeSkrg"`
	JmlBlnProyek                 int       `gorm:"column:jml_bln_proyek" json:"jmlBlnProyek"`
	HargaDgPpn                   float64   `gorm:"column:harga_dg_ppn" json:"hargaDgPpn"`
	HargaTnpPpn                  float64   `gorm:"column:harga_tnp_ppn" json:"hargaTnpPpn"`
	JumlahTim                    int       `gorm:"column:jumlah_tim" json:"jumlahTim"`
	RatePlan                     float64   `gorm:"column:rate_plan" json:"ratePlan"`
	KategoriPlan                 string    `gorm:"column:kategori_plan" json:"kategoriPlan"`
	RateActual                   float64   `gorm:"column:rate_actual" json:"rateActual"`
	KategoriActual               string    `gorm:"column:kategori_actual" json:"kategoriActual"`
	Tim                          string    `gorm:"column:tim" json:"tim"`
	StatusProject                string    `gorm:"column:status_project" json:"statusProject"`
	JmlTermin                    int       `gorm:"column:jml_termin" json:"jmlTermin"`
	TerminTerbayar               int       `gorm:"column:termin_terbayar" json:"terminTerbayar"`
	SisaTerminBlmTerbayar        int       `gorm:"column:sisa_termin_blm_terbayar" json:"sisaTerminBlmTerbayar"`
	StatusTerminTerakhir         string    `gorm:"column:status_termin_terakhir" json:"statusTerminTerakhir"`
	NoAddProyek                  string    `gorm:"column:no_add_proyek" json:"noAddProyek"`
	TerminAdd                    int       `gorm:"column:termin_add" json:"terminAdd"`
	HasilSurveyKepuasanPelanggan string    `gorm:"column:hasil_survey_kepuasan_pelanggan" json:"hasilSurveyKepuasanPelanggan"`
	LinkSurveyKepuasanPelanggan  string    `gorm:"column:link_survey_kepuasan_pelanggan" json:"linkSurveyKepuasanPelanggan"`
	CreatedAt                    time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviProjectMonitoring) TableName() string {
	return "sim.SVI_Project_Monitoring"
}
