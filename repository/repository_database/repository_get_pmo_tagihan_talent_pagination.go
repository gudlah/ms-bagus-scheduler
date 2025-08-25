package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository DatabaseRepositoryImpl) GetPmoTagihanTalentPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.PmoTagihanTalent{}).
		Count(&result).
		Error

	return int(result), err
}
