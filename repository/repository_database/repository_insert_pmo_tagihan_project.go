package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPmoTagihanProjectRepository(data []entity.PmoTagihanProject) error {
	return repository.Database.Create(&data).Error
}
