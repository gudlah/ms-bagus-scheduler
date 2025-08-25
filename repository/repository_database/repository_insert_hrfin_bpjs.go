package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertHrfinBpjsRepository(data []entity.HrfinBpjs) error {
	return repository.Database.Create(&data).Error
}
