package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetPmoTagihanTalentRepository(limit, offset int) (res []entity.PmoTagihanTalent, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.PmoTagihanTalent{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
