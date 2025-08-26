package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmLogBookRepository(data []entity.DtmLogBook) error {
	return repository.Database.Create(&data).Error
}
