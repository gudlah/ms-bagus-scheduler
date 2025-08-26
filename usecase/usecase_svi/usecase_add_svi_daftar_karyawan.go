package usecase_svi

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/models/entity"
)

func (usecase *SviUsecaseImpl) AddSviDaftarKaryawanUsecase(kosong interface{}, bodyRequest dto.ReqStructAddSviDaftarKaryawan) (httpCode int, res dto.Res) {
	if len(bodyRequest.Payload) > 0 {
		sekarang := helpers.NowTime()
		dataInsert := make([]entity.SviDaftarKaryawan, len(bodyRequest.Payload))

		for index, request := range bodyRequest.Payload {
			dataInsert[index] = entity.SviDaftarKaryawan{
				Nama:                request.Nama,
				Nip:                 request.Nip,
				Nik:                 request.Nik,
				TglLahir:            helpers.StringToTime(request.TglLahir),
				AlamatKtp:           request.AlamatKtp,
				AlamatTempatTinggal: request.AlamatTempatTinggal,
				StatusPernikahan:    request.StatusPernikahan,
				Agama:               request.Agama,
				JenjangPendidikan:   request.JenjangPendidikan,
				Jurusan:             request.Jurusan,
				Universitas:         request.Universitas,
				Role:                request.Role,
				StatusKaryawan:      request.StatusKaryawan,
				CreatedAt:           sekarang,
			}
		}

		err := usecase.DatabaseRepository.InsertSviDaftarKaryawanRepository(dataInsert)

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
