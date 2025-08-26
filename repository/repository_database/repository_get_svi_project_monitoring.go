package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviProjectMonitoringRepository(limit, offset int) (res []entity.SviProjectMonitoring, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviProjectMonitoring{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
