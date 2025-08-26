package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmGajiRepository(data []entity.DtmGaji) error {
	return repository.Database.Create(&data).Error
}
