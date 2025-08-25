package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPmoTagihanTalentRepository(data []entity.PmoTagihanTalent) error {
	return repository.Database.Create(&data).Error
}
