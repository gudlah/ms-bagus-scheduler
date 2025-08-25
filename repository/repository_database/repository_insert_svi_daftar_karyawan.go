package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviDaftarKaryawanRepository(data []entity.SviDaftarKaryawan) error {
	return repository.Database.Create(&data).Error
}
