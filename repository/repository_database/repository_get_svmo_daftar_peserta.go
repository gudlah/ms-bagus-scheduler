package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSvmoDaftarPesertaRepository(limit, offset int) (res []entity.SvmoDaftarPeserta, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SvmoDaftarPeserta{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
