package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *DtmUsecaseImpl) AddDtmLogBookUsecase(kosong interface{}, bodyRequest dto.ReqStructAddDtmLogBook) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.DtmLogBook, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.DtmLogBook{
				NamaTalent:           request.NamaTalent,
				Nip:                  request.Nip,
				Role:                 request.Role,
				NamaSingkatanProyek:  request.NamaSingkatanProyek,
				Client:               request.Client,
				HkCuti:               request.HkCuti,
				HkSakit:              request.HkSakit,
				HkWorkshop:           request.HkWorkshop,
				JmlHkMasuk:           request.JmlHkMasuk,
				Pic:                  request.Pic,
				MaxHk:                request.MaxHk,
				DeskripsiTotalLembur: request.DeskripsiTotalLembur,
				TotalLemburJam:       request.TotalLemburJam,
				TotalLemburJamAcc:    request.TotalLemburJamAcc,
				SisaLogbookHk:        request.SisaLogbookHk,
				PointLogbook:         request.PointLogbook,
				TglPenyerahanLaporan: request.TglPenyerahanLaporan,
				TotalPointLogbook:    request.TotalPointLogbook,
				TglWaDu:              helpers.StringToTime(request.TglWaDu),
				PointWaDu:            request.PointWaDu,
				TglModul:             helpers.StringToTime(request.TglModul),
				JudulModul:           request.JudulModul,
				JmlSlide:             request.JmlSlide,
				PointModul:           request.PointModul,
				TotalPointPrestasi:   request.TotalPointPrestasi,
				WawancaraOrang:       request.WawancaraOrang,
				TrainingJam:          request.TrainingJam,
				Wawancara:            request.Wawancara,
				Penilaian:            request.Penilaian,
				Keterangan:           request.Keterangan,
				Bulan:                helpers.StringToTime(request.Bulan),
				CreatedAt:            sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertDtmLogBookRepository(dataInsert)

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
