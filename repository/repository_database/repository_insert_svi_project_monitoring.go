package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviProjectMonitoringRepository(data []entity.SviProjectMonitoring) error {
	return repository.Database.Create(&data).Error
}
