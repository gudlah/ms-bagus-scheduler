package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviDaftarKaryawanRepository(limit, offset int) (res []entity.SviDaftarKaryawan, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviDaftarKaryawan{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
