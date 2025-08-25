package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPmoTagihanProjectRepository(data []entity.PmoTagihanProject) error {
	return repository.Database.Create(&data).Error
}
