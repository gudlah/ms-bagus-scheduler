package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository DatabaseRepositoryImpl) GetPmoTagihanProjectPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.PmoTagihanProject{}).
		Count(&result).
		Error

	return int(result), err
}
