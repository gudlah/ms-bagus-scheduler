package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertHrfinBpjsRepository(data []entity.HrfinBpjs) error {
	return repository.Database.Create(&data).Error
}
