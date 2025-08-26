package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetHrfinBpjsRepository(limit, offset int) (res []entity.HrfinBpjs, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.HrfinBpjs{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
