package usecase_dtm

import (
	"ms-sv-sim/helpers"
	"ms-sv-sim/models/dto"
	"ms-sv-sim/models/entity"
)

func (usecase *DtmUsecaseImpl) EditDtmGajiUsecase(kosong interface{}, id int, bodyRequest dto.ReqStructEditDtmGaji) (httpCode int, res dto.Res) {
	cekData, err := usecase.DatabaseRepository.GetDtmGajiByIdRepository(id)
	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else if cekData.Id == 0 {
		httpCode, res = helpers.ResSuccess(false, "1003", "Data not found", kosong)
	} else {

		dataEdit := entity.DtmGaji{
			Nama:        bodyRequest.Nama,
			Nip:         bodyRequest.Nip,
			KontrakSd:   helpers.StringToTime(bodyRequest.KontrakSd),
			GajiGross:   bodyRequest.GajiGross,
			GajiNet:     bodyRequest.GajiNet,
			Gaji13:      bodyRequest.Gaji13,
			THR:         bodyRequest.THR,
			HonorProyek: bodyRequest.HonorProyek,
			Penjelasan:  bodyRequest.Penjelasan,
			BPJSTkKryw:  bodyRequest.BPJSTkKryw,
			BPJSKesKryw: bodyRequest.BPJSKesKryw,
			PPH21:       bodyRequest.PPH21,
			LemburDrHr:  bodyRequest.LemburDrHr,
			Periode:     helpers.StringToTime(bodyRequest.Periode),
		}

		err = usecase.DatabaseRepository.UpdateDtmGajiRepository(cekData.Id, dataEdit)
		if err != nil {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
		}
	}

	return
}
