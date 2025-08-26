package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviProjectMonitoringUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviProjectMonitoring) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviProjectMonitoring, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviProjectMonitoring{
				TglSpk:                       helpers.StringToTime(request.TglSpk),
				NoSpk:                        request.NoSpk,
				NamaPekerjaan:                request.NamaPekerjaan,
				Link:                         request.Link,
				NamaDoc:                      request.NamaDoc,
				NamaSingkatanProyek:          request.NamaSingkatanProyek,
				DivisiClient:                 request.DivisiClient,
				PmSvi:                        request.PmSvi,
				PicClient:                    request.PicClient,
				TglStart:                     helpers.StringToTime(request.TglStart),
				TglStop:                      helpers.StringToTime(request.TglStop),
				DurasiKeSkrg:                 request.DurasiKeSkrg,
				JmlBlnProyek:                 request.JmlBlnProyek,
				HargaDgPpn:                   request.HargaDgPpn,
				HargaTnpPpn:                  request.HargaTnpPpn,
				JumlahTim:                    request.JumlahTim,
				RatePlan:                     request.RatePlan,
				KategoriPlan:                 request.KategoriPlan,
				RateActual:                   request.RateActual,
				KategoriActual:               request.KategoriActual,
				Tim:                          request.Tim,
				StatusProject:                request.StatusProject,
				JmlTermin:                    request.JmlTermin,
				TerminTerbayar:               request.TerminTerbayar,
				SisaTerminBlmTerbayar:        request.SisaTerminBlmTerbayar,
				StatusTerminTerakhir:         request.StatusTerminTerakhir,
				NoAddProyek:                  request.NoAddProyek,
				TerminAdd:                    request.TerminAdd,
				HasilSurveyKepuasanPelanggan: request.HasilSurveyKepuasanPelanggan,
				LinkSurveyKepuasanPelanggan:  request.LinkSurveyKepuasanPelanggan,
				CreatedAt:                    sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviProjectMonitoringRepository(dataInsert)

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
