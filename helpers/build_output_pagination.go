package helpers

import "ms-bagus-scheduler/models/dto"

func BuildOutputPagination(param dto.ParamPaginationRequirement) (pagination dto.ResPagination, httpCode int, res dto.Res) {
	pagination = dto.ResPagination{
		Results:   param.Data,
		Paginator: BuildPaginator(param.Page, param.Limit, param.TotalData, param.JumlahDataTampil),
	}
	if param.Page < 1 || param.Page > pagination.Paginator.TotalPages || param.Limit < 1 {
		httpCode, res = ResInvalidValue(param.Kosong)
	}
	return
}
