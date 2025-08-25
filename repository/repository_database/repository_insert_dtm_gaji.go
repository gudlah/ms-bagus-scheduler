package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmGajiRepository(data []entity.DtmGaji) error {
	return repository.Database.Create(&data).Error
}
