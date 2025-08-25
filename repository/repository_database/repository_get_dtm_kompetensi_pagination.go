package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository DatabaseRepositoryImpl) GetDtmKompetensiPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.DtmKompetensi{}).
		Count(&result).
		Error

	return int(result), err
}
