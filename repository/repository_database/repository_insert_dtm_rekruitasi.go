package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmRekruitasiRepository(data []entity.DtmRekruitasi) error {
	return repository.Database.Create(&data).Error
}
