package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmKompetensiRepository(limit, offset int) (res []entity.DtmKompetensi, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmKompetensi{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
