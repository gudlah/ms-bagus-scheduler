package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmRekruitasiRepository(limit, offset int) (res []entity.DtmRekruitasi, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmRekruitasi{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
