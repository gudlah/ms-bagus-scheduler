package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSvmoDaftarPesertaRepository(data []entity.SvmoDaftarPeserta) error {
	return repository.Database.Create(&data).Error
}
