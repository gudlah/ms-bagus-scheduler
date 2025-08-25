package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmKontrakTalentRepository(data []entity.DtmKontrakTalent) error {
	return repository.Database.Create(&data).Error
}
