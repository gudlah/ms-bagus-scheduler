package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmRekruitasiRepository(data []entity.DtmRekruitasi) error {
	return repository.Database.Create(&data).Error
}
