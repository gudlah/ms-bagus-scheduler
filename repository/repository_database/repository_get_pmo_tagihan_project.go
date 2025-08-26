package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetPmoTagihanProjectRepository(limit, offset int) (res []entity.PmoTagihanProject, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.PmoTagihanProject{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
