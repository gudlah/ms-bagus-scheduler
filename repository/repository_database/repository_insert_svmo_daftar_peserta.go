package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSvmoDaftarPesertaRepository(data []entity.SvmoDaftarPeserta) error {
	return repository.Database.Create(&data).Error
}
