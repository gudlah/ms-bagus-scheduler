package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertHrfinRekeningRepository(data []entity.HrfinRekening) error {
	return repository.Database.Create(&data).Error
}
