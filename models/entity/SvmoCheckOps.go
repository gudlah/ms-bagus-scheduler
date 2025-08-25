package entity

import "time"

type SvmoCheckOps struct {
	Id                                                    int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	JudulEvent                                            string    `gorm:"column:judul_event" json:"judulEvent"`
	JenisEvent                                            string    `gorm:"column:jenis_event" json:"jenisEvent"`
	TglAcaraStart                                         time.Time `gorm:"column:tgl_acara_start" json:"tglAcaraStart"`
	TglAcaraStop                                          time.Time `gorm:"column:tgl_acara_stop" json:"tglAcaraStop"`
	Keterangan                                            string    `gorm:"column:keterangan" json:"keterangan"`
	PersiapanPeserta1Pic                                  string    `gorm:"column:persiapan_peserta1_pic" json:"persiapanPeserta1Pic"`
	PersiapanPeserta1Checklist                            bool      `gorm:"column:persiapan_peserta1_checklist" json:"persiapanPeserta1Checklist"`
	PersiapanPeserta1Keterangan                           string    `gorm:"column:persiapan_peserta1_keterangan" json:"persiapanPeserta1Keterangan"`
	PersiapanPeserta2Pic                                  string    `gorm:"column:persiapan_peserta2_pic" json:"persiapanPeserta2Pic"`
	PersiapanPeserta2Checklist                            bool      `gorm:"column:persiapan_peserta2_checklist" json:"persiapanPeserta2Checklist"`
	PersiapanPeserta2Keterangan                           string    `gorm:"column:persiapan_peserta2_keterangan" json:"persiapanPeserta2Keterangan"`
	PersiapanMateriPic                                    string    `gorm:"column:persiapan_materi_pic" json:"persiapanMateriPic"`
	PersiapanMateriChecklist                              bool      `gorm:"column:persiapan_materi_checklist" json:"persiapanMateriChecklist"`
	PersiapanMateriKeterangan                             string    `gorm:"column:persiapan_materi_keterangan" json:"persiapanMateriKeterangan"`
	PersiapanMateriH234Pic                                string    `gorm:"column:persiapan_materi_h234_pic" json:"persiapanMateriH234Pic"`
	PersiapanMateriH234Checklist                          bool      `gorm:"column:persiapan_materi_h234_checklist" json:"persiapanMateriH234Checklist"`
	PersiapanMateriH234Keterangan                         string    `gorm:"column:persiapan_materi_h234_keterangan" json:"persiapanMateriH234Keterangan"`
	PersiapanLinkMateriPembahasanPic                      string    `gorm:"column:persiapan_link_materi_pembahasan_pic" json:"persiapanLinkMateriPembahasanPic"`
	PersiapanLinkMateriPembahasanChecklist                bool      `gorm:"column:persiapan_link_materi_pembahasan_checklist" json:"persiapanLinkMateriPembahasanChecklist"`
	PersiapanLinkMateriPembahasanKeterangan               string    `gorm:"column:persiapan_link_materi_pembahasan_keterangan" json:"persiapanLinkMateriPembahasanKeterangan"`
	AktivitasPemaparanMateriLinkZoomPic                   string    `gorm:"column:aktivitas_pemaparan_materi_link_zoom_pic" json:"aktivitasPemaparanMateriLinkZoomPic"`
	AktivitasPemaparanMateriLinkZoomChecklist             bool      `gorm:"column:aktivitas_pemaparan_materi_link_zoom_checklist" json:"aktivitasPemaparanMateriLinkZoomChecklist"`
	AktivitasPemaparanMateriLinkZoomKeterangan            string    `gorm:"column:aktivitas_pemaparan_materi_link_zoom_keterangan" json:"aktivitasPemaparanMateriLinkZoomKeterangan"`
	AktivitasPemaparanMateriCvNarasumberPic               string    `gorm:"column:aktivitas_pemaparan_materi_cv_narasumber_pic" json:"aktivitasPemaparanMateriCvNarasumberPic"`
	AktivitasPemaparanMateriCvNarasumberChecklist         bool      `gorm:"column:aktivitas_pemaparan_materi_cv_narasumber_checklist" json:"aktivitasPemaparanMateriCvNarasumberChecklist"`
	AktivitasPemaparanMateriCvNarasumberKeterangan        string    `gorm:"column:aktivitas_pemaparan_materi_cv_narasumber_keterangan" json:"aktivitasPemaparanMateriCvNarasumberKeterangan"`
	AktivitasPemaparanMateriJadwalAcaraPic                string    `gorm:"column:aktivitas_pemaparan_materi_jadwal_acara_pic" json:"aktivitasPemaparanMateriJadwalAcaraPic"`
	AktivitasPemaparanMateriJadwalAcaraChecklist          bool      `gorm:"column:aktivitas_pemaparan_materi_jadwal_acara_checklist" json:"aktivitasPemaparanMateriJadwalAcaraChecklist"`
	AktivitasPemaparanMateriJadwalAcaraKeterangan         string    `gorm:"column:aktivitas_pemaparan_materi_jadwal_acara_keterangan" json:"aktivitasPemaparanMateriJadwalAcaraKeterangan"`
	AktivitasPemaparanMateriAbsensiPic                    string    `gorm:"column:aktivitas_pemaparan_materi_absensi_pic" json:"aktivitasPemaparanMateriAbsensiPic"`
	AktivitasPemaparanMateriAbsensiChecklist              bool      `gorm:"column:aktivitas_pemaparan_materi_absensi_checklist" json:"aktivitasPemaparanMateriAbsensiChecklist"`
	AktivitasPemaparanMateriAbsensiKeterangan             string    `gorm:"column:aktivitas_pemaparan_materi_absensi_keterangan" json:"aktivitasPemaparanMateriAbsensiKeterangan"`
	AktivitasPemaparanMateriBackgroundPembicaraPic        string    `gorm:"column:aktivitas_pemaparan_materi_background_pembicara_pic" json:"aktivitasPemaparanMateriBackgroundPembicaraPic"`
	AktivitasPemaparanMateriBackgroundPembicaraChecklist  bool      `gorm:"column:aktivitas_pemaparan_materi_background_pembicara_checklist" json:"aktivitasPemaparanMateriBackgroundPembicaraChecklist"`
	AktivitasPemaparanMateriBackgroundPembicaraKeterangan string    `gorm:"column:aktivitas_pemaparan_materi_background_pembicara_keterangan" json:"aktivitasPemaparanMateriBackgroundPembicaraKeterangan"`
	AktivitasPemaparanMateriMateriPic                     string    `gorm:"column:aktivitas_pemaparan_materi_materi_pic" json:"aktivitasPemaparanMateriMateriPic"`
	AktivitasPemaparanMateriMateriChecklist               bool      `gorm:"column:aktivitas_pemaparan_materi_materi_checklist" json:"aktivitasPemaparanMateriMateriChecklist"`
	AktivitasPemaparanMateriMateriKeterangan              string    `gorm:"column:aktivitas_pemaparan_materi_materi_keterangan" json:"aktivitasPemaparanMateriMateriKeterangan"`
	AktivitasPemaparanMateriModeratorPic                  string    `gorm:"column:aktivitas_pemaparan_materi_moderator_pic" json:"aktivitasPemaparanMateriModeratorPic"`
	AktivitasPemaparanMateriModeratorChecklist            bool      `gorm:"column:aktivitas_pemaparan_materi_moderator_checklist" json:"aktivitasPemaparanMateriModeratorChecklist"`
	AktivitasPemaparanMateriModeratorKeterangan           string    `gorm:"column:aktivitas_pemaparan_materi_moderator_keterangan" json:"aktivitasPemaparanMateriModeratorKeterangan"`
	AktivitasUjianFormSoalTestPic                         string    `gorm:"column:aktivitas_ujian_form_soal_test_pic" json:"aktivitasUjianFormSoalTestPic"`
	AktivitasUjianFormSoalTestChecklist                   bool      `gorm:"column:aktivitas_ujian_form_soal_test_checklist" json:"aktivitasUjianFormSoalTestChecklist"`
	AktivitasUjianFormSoalTestKeterangan                  string    `gorm:"column:aktivitas_ujian_form_soal_test_keterangan" json:"aktivitasUjianFormSoalTestKeterangan"`
	AktivitasPenilaianAcaraFormPic                        string    `gorm:"column:aktivitas_penilaian_acara_form_pic" json:"aktivitasPenilaianAcaraFormPic"`
	AktivitasPenilaianAcaraFormChecklist                  bool      `gorm:"column:aktivitas_penilaian_acara_form_checklist" json:"aktivitasPenilaianAcaraFormChecklist"`
	AktivitasPenilaianAcaraFormKeterangan                 string    `gorm:"column:aktivitas_penilaian_acara_form_keterangan" json:"aktivitasPenilaianAcaraFormKeterangan"`
	AdministrasiSuratPenugasanPic                         string    `gorm:"column:administrasi_surat_penugasan_pic" json:"administrasiSuratPenugasanPic"`
	AdministrasiSuratPenugasanChecklist                   bool      `gorm:"column:administrasi_surat_penugasan_checklist" json:"administrasiSuratPenugasanChecklist"`
	AdministrasiSuratPenugasanKeterangan                  string    `gorm:"column:administrasi_surat_penugasan_keterangan" json:"administrasiSuratPenugasanKeterangan"`
	AdministrasiCaraPenagihanPic                          string    `gorm:"column:administrasi_cara_penagihan_pic" json:"administrasiCaraPenagihanPic"`
	AdministrasiCaraPenagihanChecklist                    bool      `gorm:"column:administrasi_cara_penagihan_checklist" json:"administrasiCaraPenagihanChecklist"`
	AdministrasiCaraPenagihanKeterangan                   string    `gorm:"column:administrasi_cara_penagihan_keterangan" json:"administrasiCaraPenagihanKeterangan"`
	AdministrasiSuratPernyataanPic                        string    `gorm:"column:administrasi_surat_pernyataan_pic" json:"administrasiSuratPernyataanPic"`
	AdministrasiSuratPernyataanChecklist                  bool      `gorm:"column:administrasi_surat_pernyataan_checklist" json:"administrasiSuratPernyataanChecklist"`
	AdministrasiSuratPernyataanKeterangan                 string    `gorm:"column:administrasi_surat_pernyataan_keterangan" json:"administrasiSuratPernyataanKeterangan"`
	AdministrasiMateriPrintPic                            string    `gorm:"column:administrasi_materi_print_pic" json:"administrasiMateriPrintPic"`
	AdministrasiMateriPrintChecklist                      bool      `gorm:"column:administrasi_materi_print_checklist" json:"administrasiMateriPrintChecklist"`
	AdministrasiMateriPrintKeterangan                     string    `gorm:"column:administrasi_materi_print_keterangan" json:"administrasiMateriPrintKeterangan"`
	ReportPenyusunanPic                                   string    `gorm:"column:report_penyusunan_pic" json:"reportPenyusunanPic"`
	ReportPenyusunanChecklist                             bool      `gorm:"column:report_penyusunan_checklist" json:"reportPenyusunanChecklist"`
	ReportPenyusunanKeterangan                            string    `gorm:"column:report_penyusunan_keterangan" json:"reportPenyusunanKeterangan"`
	ReportPengumpulanTugasPic                             string    `gorm:"column:report_pengumpulan_tugas_pic" json:"reportPengumpulanTugasPic"`
	ReportPengumpulanTugasChecklist                       bool      `gorm:"column:report_pengumpulan_tugas_checklist" json:"reportPengumpulanTugasChecklist"`
	ReportPengumpulanTugasKeterangan                      string    `gorm:"column:report_pengumpulan_tugas_keterangan" json:"reportPengumpulanTugasKeterangan"`
	ReportAbsensiPic                                      string    `gorm:"column:report_absensi_pic" json:"reportAbsensiPic"`
	ReportAbsensiChecklist                                bool      `gorm:"column:report_absensi_checklist" json:"reportAbsensiChecklist"`
	ReportAbsensiKeterangan                               string    `gorm:"column:report_absensi_keterangan" json:"reportAbsensiKeterangan"`
	Status                                                string    `gorm:"column:status" json:"status"`
	CreatedAt                                             time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SvmoCheckOps) TableName() string {
	return "sim.SVMO_Check_Ops"
}
