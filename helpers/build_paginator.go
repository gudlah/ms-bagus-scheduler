package helpers

import (
	"math"
	"ms-bagus-scheduler/models/dto"
)

func BuildPaginator(page, limit, totalAllRecords, countData int) dto.Paginator {
	paginator := dto.Paginator{
		CurrentPage:  page,
		PerPage:      countData,
		TotalRecords: totalAllRecords,
		TotalPages:   int(math.Ceil(float64(totalAllRecords) / float64(limit))),
		PreviousPage: page,
		NextPage:     page,
	}

	if totalAllRecords == 0 {
		paginator.TotalPages = 1
	}

	if page > 1 {
		paginator.PreviousPage = page - 1
	}
	if page > paginator.TotalPages {
		paginator.NextPage = paginator.TotalPages
	} else if page != paginator.TotalPages {
		paginator.NextPage = page + 1
	}
	return paginator
}
