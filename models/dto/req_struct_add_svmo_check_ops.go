package dto

type ReqStructAddSvmoCheckOps struct {
	Payload []PayloadReqStructAddSvmoCheckOps `json:"payload"`
}

type PayloadReqStructAddSvmoCheckOps struct {
	JudulEvent                                            string `json:"judulEvent"`
	JenisEvent                                            string `json:"jenisEvent"`
	TglAcaraStart                                         string `json:"tglAcaraStart"`
	TglAcaraStop                                          string `json:"tglAcaraStop"`
	Keterangan                                            string `json:"keterangan"`
	PersiapanPeserta1Pic                                  string `json:"persiapanPeserta1Pic"`
	PersiapanPeserta1Checklist                            bool   `json:"persiapanPeserta1Checklist"`
	PersiapanPeserta1Keterangan                           string `json:"persiapanPeserta1Keterangan"`
	PersiapanPeserta2Pic                                  string `json:"persiapanPeserta2Pic"`
	PersiapanPeserta2Checklist                            bool   `json:"persiapanPeserta2Checklist"`
	PersiapanPeserta2Keterangan                           string `json:"persiapanPeserta2Keterangan"`
	PersiapanMateriPic                                    string `json:"persiapanMateriPic"`
	PersiapanMateriChecklist                              bool   `json:"persiapanMateriChecklist"`
	PersiapanMateriKeterangan                             string `json:"persiapanMateriKeterangan"`
	PersiapanMateriH234Pic                                string `json:"persiapanMateriH234Pic"`
	PersiapanMateriH234Checklist                          bool   `json:"persiapanMateriH234Checklist"`
	PersiapanMateriH234Keterangan                         string `json:"persiapanMateriH234Keterangan"`
	PersiapanLinkMateriPembahasanPic                      string `json:"persiapanLinkMateriPembahasanPic"`
	PersiapanLinkMateriPembahasanChecklist                bool   `json:"persiapanLinkMateriPembahasanChecklist"`
	PersiapanLinkMateriPembahasanKeterangan               string `json:"persiapanLinkMateriPembahasanKeterangan"`
	AktivitasPemaparanMateriLinkZoomPic                   string `json:"aktivitasPemaparanMateriLinkZoomPic"`
	AktivitasPemaparanMateriLinkZoomChecklist             bool   `json:"aktivitasPemaparanMateriLinkZoomChecklist"`
	AktivitasPemaparanMateriLinkZoomKeterangan            string `json:"aktivitasPemaparanMateriLinkZoomKeterangan"`
	AktivitasPemaparanMateriCvNarasumberPic               string `json:"aktivitasPemaparanMateriCvNarasumberPic"`
	AktivitasPemaparanMateriCvNarasumberChecklist         bool   `json:"aktivitasPemaparanMateriCvNarasumberChecklist"`
	AktivitasPemaparanMateriCvNarasumberKeterangan        string `json:"aktivitasPemaparanMateriCvNarasumberKeterangan"`
	AktivitasPemaparanMateriJadwalAcaraPic                string `json:"aktivitasPemaparanMateriJadwalAcaraPic"`
	AktivitasPemaparanMateriJadwalAcaraChecklist          bool   `json:"aktivitasPemaparanMateriJadwalAcaraChecklist"`
	AktivitasPemaparanMateriJadwalAcaraKeterangan         string `json:"aktivitasPemaparanMateriJadwalAcaraKeterangan"`
	AktivitasPemaparanMateriAbsensiPic                    string `json:"aktivitasPemaparanMateriAbsensiPic"`
	AktivitasPemaparanMateriAbsensiChecklist              bool   `json:"aktivitasPemaparanMateriAbsensiChecklist"`
	AktivitasPemaparanMateriAbsensiKeterangan             string `json:"aktivitasPemaparanMateriAbsensiKeterangan"`
	AktivitasPemaparanMateriBackgroundPembicaraPic        string `json:"aktivitasPemaparanMateriBackgroundPembicaraPic"`
	AktivitasPemaparanMateriBackgroundPembicaraChecklist  bool   `json:"aktivitasPemaparanMateriBackgroundPembicaraChecklist"`
	AktivitasPemaparanMateriBackgroundPembicaraKeterangan string `json:"aktivitasPemaparanMateriBackgroundPembicaraKeterangan"`
	AktivitasPemaparanMateriMateriPic                     string `json:"aktivitasPemaparanMateriMateriPic"`
	AktivitasPemaparanMateriMateriChecklist               bool   `json:"aktivitasPemaparanMateriMateriChecklist"`
	AktivitasPemaparanMateriMateriKeterangan              string `json:"aktivitasPemaparanMateriMateriKeterangan"`
	AktivitasPemaparanMateriModeratorPic                  string `json:"aktivitasPemaparanMateriModeratorPic"`
	AktivitasPemaparanMateriModeratorChecklist            bool   `json:"aktivitasPemaparanMateriModeratorChecklist"`
	AktivitasPemaparanMateriModeratorKeterangan           string `json:"aktivitasPemaparanMateriModeratorKeterangan"`
	AktivitasUjianFormSoalTestPic                         string `json:"aktivitasUjianFormSoalTestPic"`
	AktivitasUjianFormSoalTestChecklist                   bool   `json:"aktivitasUjianFormSoalTestChecklist"`
	AktivitasUjianFormSoalTestKeterangan                  string `json:"aktivitasUjianFormSoalTestKeterangan"`
	AktivitasPenilaianAcaraFormPic                        string `json:"aktivitasPenilaianAcaraFormPic"`
	AktivitasPenilaianAcaraFormChecklist                  bool   `json:"aktivitasPenilaianAcaraFormChecklist"`
	AktivitasPenilaianAcaraFormKeterangan                 string `json:"aktivitasPenilaianAcaraFormKeterangan"`
	AdministrasiSuratPenugasanPic                         string `json:"administrasiSuratPenugasanPic"`
	AdministrasiSuratPenugasanChecklist                   bool   `json:"administrasiSuratPenugasanChecklist"`
	AdministrasiSuratPenugasanKeterangan                  string `json:"administrasiSuratPenugasanKeterangan"`
	AdministrasiCaraPenagihanPic                          string `json:"administrasiCaraPenagihanPic"`
	AdministrasiCaraPenagihanChecklist                    bool   `json:"administrasiCaraPenagihanChecklist"`
	AdministrasiCaraPenagihanKeterangan                   string `json:"administrasiCaraPenagihanKeterangan"`
	AdministrasiSuratPernyataanPic                        string `json:"administrasiSuratPernyataanPic"`
	AdministrasiSuratPernyataanChecklist                  bool   `json:"administrasiSuratPernyataanChecklist"`
	AdministrasiSuratPernyataanKeterangan                 string `json:"administrasiSuratPernyataanKeterangan"`
	AdministrasiMateriPrintPic                            string `json:"administrasiMateriPrintPic"`
	AdministrasiMateriPrintChecklist                      bool   `json:"administrasiMateriPrintChecklist"`
	AdministrasiMateriPrintKeterangan                     string `json:"administrasiMateriPrintKeterangan"`
	ReportPenyusunanPic                                   string `json:"reportPenyusunanPic"`
	ReportPenyusunanChecklist                             bool   `json:"reportPenyusunanChecklist"`
	ReportPenyusunanKeterangan                            string `json:"reportPenyusunanKeterangan"`
	ReportPengumpulanTugasPic                             string `json:"reportPengumpulanTugasPic"`
	ReportPengumpulanTugasChecklist                       bool   `json:"reportPengumpulanTugasChecklist"`
	ReportPengumpulanTugasKeterangan                      string `json:"reportPengumpulanTugasKeterangan"`
	ReportAbsensiPic                                      string `json:"reportAbsensiPic"`
	ReportAbsensiChecklist                                bool   `json:"reportAbsensiChecklist"`
	ReportAbsensiKeterangan                               string `json:"reportAbsensiKeterangan"`
	Status                                                string `json:"status"`
}
