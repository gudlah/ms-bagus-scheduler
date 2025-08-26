package usecase_dtm

import (
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
)

func (usecase *DtmUsecaseImpl) DeleteDtmGajiUsecase(kosong interface{}, id int) (httpCode int, res dto.Res) {
	cekData, err := usecase.DatabaseRepository.GetDtmGajiByIdRepository(id)
	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
	} else if cekData.Id == 0 {
		httpCode, res = helpers.ResSuccess(false, "1003", "Data not found", kosong)
	} else {
		err = usecase.DatabaseRepository.DeleteDtmGajiRepository(cekData.Id)
		if err != nil {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", kosong)
		}
	}

	return
}
