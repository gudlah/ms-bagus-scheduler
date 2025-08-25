package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository DatabaseRepositoryImpl) GetSvmoDaftarPesertaPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.SvmoDaftarPeserta{}).
		Count(&result).
		Error

	return int(result), err
}
