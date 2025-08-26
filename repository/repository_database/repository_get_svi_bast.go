package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviBastRepository(limit, offset int) (res []entity.SviBast, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviBast{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
