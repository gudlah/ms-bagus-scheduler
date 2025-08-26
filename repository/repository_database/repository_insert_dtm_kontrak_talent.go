package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmKontrakTalentRepository(data []entity.DtmKontrakTalent) error {
	return repository.Database.Create(&data).Error
}
