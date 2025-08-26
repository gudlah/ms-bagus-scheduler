package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmKompetensiRepository(data []entity.DtmKompetensi) error {
	return repository.Database.Create(&data).Error
}
