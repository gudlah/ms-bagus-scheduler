package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmKompetensiRepository(data []entity.DtmKompetensi) error {
	return repository.Database.Create(&data).Error
}
