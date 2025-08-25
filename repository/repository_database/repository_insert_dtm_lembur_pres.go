package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmLemburPresRepository(data []entity.DtmLemburPres) error {
	return repository.Database.Create(&data).Error
}
