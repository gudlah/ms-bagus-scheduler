package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSvmoCheckOpsRepository(limit, offset int) (res []entity.SvmoCheckOps, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SvmoCheckOps{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
