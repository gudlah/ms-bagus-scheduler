package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviManajemenMutuRepository(data []entity.SviManajemenMutu) error {
	return repository.Database.Create(&data).Error
}
