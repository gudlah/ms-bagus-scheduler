package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSvmoEventRepository(limit, offset int) (res []entity.SvmoEvent, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SvmoEvent{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
