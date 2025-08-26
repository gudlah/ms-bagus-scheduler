package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmMappingRepository(data []entity.DtmMapping) error {
	return repository.Database.Create(&data).Error
}
