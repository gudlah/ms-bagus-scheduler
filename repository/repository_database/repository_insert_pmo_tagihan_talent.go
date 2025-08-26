package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPmoTagihanTalentRepository(data []entity.PmoTagihanTalent) error {
	return repository.Database.Create(&data).Error
}
