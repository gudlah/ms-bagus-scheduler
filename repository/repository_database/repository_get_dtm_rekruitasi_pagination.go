package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository DatabaseRepositoryImpl) GetDtmRekruitasiPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.DtmRekruitasi{}).
		Count(&result).
		Error

	return int(result), err
}
