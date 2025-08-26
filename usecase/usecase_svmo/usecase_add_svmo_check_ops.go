package usecase_svmo

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SvmoUsecaseImpl) AddSvmoCheckOpsUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSvmoCheckOps) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SvmoCheckOps, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SvmoCheckOps{
				JudulEvent:                                            request.JudulEvent,
				JenisEvent:                                            request.JenisEvent,
				TglAcaraStart:                                         helpers.StringToTime(request.TglAcaraStart),
				TglAcaraStop:                                          helpers.StringToTime(request.TglAcaraStop),
				Keterangan:                                            request.Keterangan,
				PersiapanPeserta1Pic:                                  request.PersiapanPeserta1Pic,
				PersiapanPeserta1Checklist:                            request.PersiapanPeserta1Checklist,
				PersiapanPeserta1Keterangan:                           request.PersiapanPeserta1Keterangan,
				PersiapanPeserta2Pic:                                  request.PersiapanPeserta2Pic,
				PersiapanPeserta2Checklist:                            request.PersiapanPeserta2Checklist,
				PersiapanPeserta2Keterangan:                           request.PersiapanPeserta2Keterangan,
				PersiapanMateriPic:                                    request.PersiapanMateriPic,
				PersiapanMateriChecklist:                              request.PersiapanMateriChecklist,
				PersiapanMateriKeterangan:                             request.PersiapanMateriKeterangan,
				PersiapanMateriH234Pic:                                request.PersiapanMateriH234Pic,
				PersiapanMateriH234Checklist:                          request.PersiapanMateriH234Checklist,
				PersiapanMateriH234Keterangan:                         request.PersiapanMateriH234Keterangan,
				PersiapanLinkMateriPembahasanPic:                      request.PersiapanLinkMateriPembahasanPic,
				PersiapanLinkMateriPembahasanChecklist:                request.PersiapanLinkMateriPembahasanChecklist,
				PersiapanLinkMateriPembahasanKeterangan:               request.PersiapanLinkMateriPembahasanKeterangan,
				AktivitasPemaparanMateriLinkZoomPic:                   request.AktivitasPemaparanMateriLinkZoomPic,
				AktivitasPemaparanMateriLinkZoomChecklist:             request.AktivitasPemaparanMateriLinkZoomChecklist,
				AktivitasPemaparanMateriLinkZoomKeterangan:            request.AktivitasPemaparanMateriLinkZoomKeterangan,
				AktivitasPemaparanMateriCvNarasumberPic:               request.AktivitasPemaparanMateriCvNarasumberPic,
				AktivitasPemaparanMateriCvNarasumberChecklist:         request.AktivitasPemaparanMateriCvNarasumberChecklist,
				AktivitasPemaparanMateriCvNarasumberKeterangan:        request.AktivitasPemaparanMateriCvNarasumberKeterangan,
				AktivitasPemaparanMateriJadwalAcaraPic:                request.AktivitasPemaparanMateriJadwalAcaraPic,
				AktivitasPemaparanMateriJadwalAcaraChecklist:          request.AktivitasPemaparanMateriJadwalAcaraChecklist,
				AktivitasPemaparanMateriJadwalAcaraKeterangan:         request.AktivitasPemaparanMateriJadwalAcaraKeterangan,
				AktivitasPemaparanMateriAbsensiPic:                    request.AktivitasPemaparanMateriAbsensiPic,
				AktivitasPemaparanMateriAbsensiChecklist:              request.AktivitasPemaparanMateriAbsensiChecklist,
				AktivitasPemaparanMateriAbsensiKeterangan:             request.AktivitasPemaparanMateriAbsensiKeterangan,
				AktivitasPemaparanMateriBackgroundPembicaraPic:        request.AktivitasPemaparanMateriBackgroundPembicaraPic,
				AktivitasPemaparanMateriBackgroundPembicaraChecklist:  request.AktivitasPemaparanMateriBackgroundPembicaraChecklist,
				AktivitasPemaparanMateriBackgroundPembicaraKeterangan: request.AktivitasPemaparanMateriBackgroundPembicaraKeterangan,
				AktivitasPemaparanMateriMateriPic:                     request.AktivitasPemaparanMateriMateriPic,
				AktivitasPemaparanMateriMateriChecklist:               request.AktivitasPemaparanMateriMateriChecklist,
				AktivitasPemaparanMateriMateriKeterangan:              request.AktivitasPemaparanMateriMateriKeterangan,
				AktivitasPemaparanMateriModeratorPic:                  request.AktivitasPemaparanMateriModeratorPic,
				AktivitasPemaparanMateriModeratorChecklist:            request.AktivitasPemaparanMateriModeratorChecklist,
				AktivitasPemaparanMateriModeratorKeterangan:           request.AktivitasPemaparanMateriModeratorKeterangan,
				AktivitasUjianFormSoalTestPic:                         request.AktivitasUjianFormSoalTestPic,
				AktivitasUjianFormSoalTestChecklist:                   request.AktivitasUjianFormSoalTestChecklist,
				AktivitasUjianFormSoalTestKeterangan:                  request.AktivitasUjianFormSoalTestKeterangan,
				AktivitasPenilaianAcaraFormPic:                        request.AktivitasPenilaianAcaraFormPic,
				AktivitasPenilaianAcaraFormChecklist:                  request.AktivitasPenilaianAcaraFormChecklist,
				AktivitasPenilaianAcaraFormKeterangan:                 request.AktivitasPenilaianAcaraFormKeterangan,
				AdministrasiSuratPenugasanPic:                         request.AdministrasiSuratPenugasanPic,
				AdministrasiSuratPenugasanChecklist:                   request.AdministrasiSuratPenugasanChecklist,
				AdministrasiSuratPenugasanKeterangan:                  request.AdministrasiSuratPenugasanKeterangan,
				AdministrasiCaraPenagihanPic:                          request.AdministrasiCaraPenagihanPic,
				AdministrasiCaraPenagihanChecklist:                    request.AdministrasiCaraPenagihanChecklist,
				AdministrasiCaraPenagihanKeterangan:                   request.AdministrasiCaraPenagihanKeterangan,
				AdministrasiSuratPernyataanPic:                        request.AdministrasiSuratPernyataanPic,
				AdministrasiSuratPernyataanChecklist:                  request.AdministrasiSuratPernyataanChecklist,
				AdministrasiSuratPernyataanKeterangan:                 request.AdministrasiSuratPernyataanKeterangan,
				AdministrasiMateriPrintPic:                            request.AdministrasiMateriPrintPic,
				AdministrasiMateriPrintChecklist:                      request.AdministrasiMateriPrintChecklist,
				AdministrasiMateriPrintKeterangan:                     request.AdministrasiMateriPrintKeterangan,
				ReportPenyusunanPic:                                   request.ReportPenyusunanPic,
				ReportPenyusunanChecklist:                             request.ReportPenyusunanChecklist,
				ReportPenyusunanKeterangan:                            request.ReportPenyusunanKeterangan,
				ReportPengumpulanTugasPic:                             request.ReportPengumpulanTugasPic,
				ReportPengumpulanTugasChecklist:                       request.ReportPengumpulanTugasChecklist,
				ReportPengumpulanTugasKeterangan:                      request.ReportPengumpulanTugasKeterangan,
				ReportAbsensiPic:                                      request.ReportAbsensiPic,
				ReportAbsensiChecklist:                                request.ReportAbsensiChecklist,
				ReportAbsensiKeterangan:                               request.ReportAbsensiKeterangan,
				Status:                                                request.Status,
				CreatedAt:                                             sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSvmoCheckOpsRepository(dataInsert)

		if err != nil {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
		}
	} else {
		httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
	}

	return
}
