package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviSalesRepository(limit, offset int) (res []entity.SviSales, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviSales{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
