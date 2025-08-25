package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmLogBookRepository(data []entity.DtmLogBook) error {
	return repository.Database.Create(&data).Error
}
